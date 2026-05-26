package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"museum-app/internal/models"
)

type MuseumRepo struct {
	DB *sql.DB
}

func NewMuseumRepo(db *sql.DB) *MuseumRepo {
	return &MuseumRepo{DB: db}
}

// GetAllExhibits поддерживает сложную фильтрацию по множеству полей
func (r *MuseumRepo) GetAllExhibits(ctx context.Context, filter models.ExhibitFilter) ([]models.Exhibit, error) {
	query := `
		SELECT e.id, e.inventory_number, e.title, a.full_name, e.creation_date, e.material, e.dimensions, l.name, l.type
		FROM exhibits e
		LEFT JOIN authors a ON e.author_id = a.id
		LEFT JOIN locations l ON e.current_location_id = l.id
		WHERE 1=1
	`
	var args []interface{}
	argId := 1

	if filter.InventoryNumber != "" {
		query += fmt.Sprintf(" AND e.inventory_number ILIKE '%%' || $%d || '%%'", argId)
		args = append(args, filter.InventoryNumber)
		argId++
	}
	if filter.AuthorName != "" {
		query += fmt.Sprintf(" AND a.full_name ILIKE '%%' || $%d || '%%'", argId)
		args = append(args, filter.AuthorName)
		argId++
	}
	if filter.Title != "" {
		query += fmt.Sprintf(" AND e.title ILIKE '%%' || $%d || '%%'", argId)
		args = append(args, filter.Title)
		argId++
	}
	if filter.Material != "" {
		query += fmt.Sprintf(" AND e.material ILIKE '%%' || $%d || '%%'", argId)
		args = append(args, filter.Material)
		argId++
	}
	if filter.LocationType != "" {
		query += fmt.Sprintf(" AND l.type = $%d", argId)
		args = append(args, filter.LocationType)
		argId++
	}

	query += " ORDER BY e.inventory_number"

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exhibits []models.Exhibit
	for rows.Next() {
		var e models.Exhibit
		var authorName, creationDate, dimensions, locName, locType sql.NullString

		err := rows.Scan(&e.ID, &e.InventoryNumber, &e.Title, &authorName, &creationDate, &e.Material, &dimensions, &locName, &locType)
		if err != nil {
			return nil, err
		}
		e.AuthorName = authorName.String
		e.CreationDate = creationDate.String
		e.Dimensions = dimensions.String
		e.LocationName = locName.String
		e.LocationType = locType.String
		exhibits = append(exhibits, e)
	}
	return exhibits, nil
}

// GetExhibitByID получает полную информацию об одном экспонате по его ID
func (r *MuseumRepo) GetExhibitByID(ctx context.Context, id string) (*models.Exhibit, error) {
	query := `
		SELECT e.id, e.inventory_number, e.title, a.full_name, e.creation_date, e.material, e.dimensions, l.name, l.type
		FROM exhibits e
		LEFT JOIN authors a ON e.author_id = a.id
		LEFT JOIN locations l ON e.current_location_id = l.id
		WHERE e.id = $1
	`
	var e models.Exhibit
	var authorName, creationDate, dimensions, locName, locType sql.NullString

	err := r.DB.QueryRowContext(ctx, query, id).Scan(&e.ID, &e.InventoryNumber, &e.Title, &authorName, &creationDate, &e.Material, &dimensions, &locName, &locType)
	if err != nil {
		return nil, err
	}
	e.AuthorName = authorName.String
	e.CreationDate = creationDate.String
	e.Dimensions = dimensions.String
	e.LocationName = locName.String
	e.LocationType = locType.String
	return &e, nil
}

// MoveExhibit выполняет транзакционное перемещение экспоната (Уровень изоляции: READ COMMITTED)
func (r *MuseumRepo) MoveExhibit(ctx context.Context, req models.MoveRequest) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback() // Откат при любой ошибке

	var fromLocationID sql.NullInt64
	// Блокируем строку экспоната для предотвращения гонки (FOR UPDATE)
	err = tx.QueryRowContext(ctx, "SELECT current_location_id FROM exhibits WHERE id = $1 FOR UPDATE", req.ExhibitID).Scan(&fromLocationID)
	if err != nil {
		return err
	}

	if !fromLocationID.Valid {
		return errors.New("нельзя переместить списанный экспонат. Сначала восстановите его")
	}

	// Записываем факт перемещения
	_, err = tx.ExecContext(ctx, `INSERT INTO movements (exhibit_id, from_location_id, to_location_id, reason, employee_responsible_id) VALUES ($1, $2, $3, $4, $5)`, req.ExhibitID, fromLocationID, req.ToLocationID, req.Reason, req.EmployeeID)
	if err != nil {
		return err
	}

	// Обновляем текущее местоположение
	_, err = tx.ExecContext(ctx, `UPDATE exhibits SET current_location_id = $1 WHERE id = $2`, req.ToLocationID, req.ExhibitID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DecommissionExhibit выполняет списание предмета с пессимистической блокировкой
func (r *MuseumRepo) DecommissionExhibit(ctx context.Context, exhibitID string, employeeID int) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var locType, locName sql.NullString
	var fromLocID sql.NullInt64

	// Блокировка строки на чтение/запись для предотвращения конкурентного списания
	err = tx.QueryRowContext(ctx, `
		SELECT l.type, l.name, e.current_location_id 
		FROM exhibits e 
		LEFT JOIN locations l ON e.current_location_id = l.id 
		WHERE e.id = $1 FOR UPDATE OF e`, exhibitID).Scan(&locType, &locName, &fromLocID)

	if err != nil {
		return err
	}

	if !fromLocID.Valid {
		return errors.New("экспонат уже был списан ранее")
	}

	// Проверка бизнес-логики: нельзя списать из зала
	if locType.String == "hall" {
		return errors.New("нельзя списать экспонат, находящийся в экспозиции (выставочном зале)")
	}

	// Запись в историю: to_location_id = NULL
	_, err = tx.ExecContext(ctx, `
		INSERT INTO movements (exhibit_id, from_location_id, to_location_id, reason, employee_responsible_id) 
		VALUES ($1, $2, NULL, 'Списание по акту', $3)`, exhibitID, fromLocID, employeeID)
	if err != nil {
		return err
	}

	// Обновление статуса: удаление привязки к локации
	_, err = tx.ExecContext(ctx, `UPDATE exhibits SET current_location_id = NULL WHERE id = $1`, exhibitID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// RestoreExhibit восстанавливает списанный предмет (возвращает в хранилище)
func (r *MuseumRepo) RestoreExhibit(ctx context.Context, exhibitID string, employeeID int) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var fromLocID sql.NullInt64

	// Проверяем статус (блокировка)
	err = tx.QueryRowContext(ctx, `SELECT current_location_id FROM exhibits WHERE id = $1 FOR UPDATE`, exhibitID).Scan(&fromLocID)
	if err != nil {
		return err
	}

	if fromLocID.Valid {
		return errors.New("экспонат не находится в архиве списанных предметов")
	}

	toLocID := 2 // По умолчанию восстанавливаем в Хранилище №1

	// Запись в историю: from_location_id = NULL
	_, err = tx.ExecContext(ctx, `
		INSERT INTO movements (exhibit_id, from_location_id, to_location_id, reason, employee_responsible_id) 
		VALUES ($1, NULL, $2, 'Восстановление из архива', $3)`, exhibitID, toLocID, employeeID)
	if err != nil {
		return err
	}

	// Обновление статуса: привязка к локации
	_, err = tx.ExecContext(ctx, `UPDATE exhibits SET current_location_id = $1 WHERE id = $2`, toLocID, exhibitID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// SendToRestoration отправляет экспонат на реставрацию и добавляет запись в журнал
func (r *MuseumRepo) SendToRestoration(ctx context.Context, exhibitID string, employeeID int) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var fromLocationID sql.NullInt64
	err = tx.QueryRowContext(ctx, "SELECT current_location_id FROM exhibits WHERE id = $1 FOR UPDATE OF exhibits", exhibitID).Scan(&fromLocationID)
	if err != nil {
		return err
	}

	if !fromLocationID.Valid {
		return errors.New("нельзя отправить на реставрацию списанный экспонат")
	}

	toLocationID := 4 // ID реставрационной мастерской

	// Записываем факт перемещения
	_, err = tx.ExecContext(ctx, `INSERT INTO movements (exhibit_id, from_location_id, to_location_id, reason, employee_responsible_id) VALUES ($1, $2, $3, $4, $5)`, exhibitID, fromLocationID, toLocationID, "Отправка на реставрацию", employeeID)
	if err != nil {
		return err
	}

	// Обновляем текущее местоположение
	_, err = tx.ExecContext(ctx, `UPDATE exhibits SET current_location_id = $1 WHERE id = $2`, toLocationID, exhibitID)
	if err != nil {
		return err
	}

	// Записываем в журнал реставрации
	_, err = tx.ExecContext(ctx, `INSERT INTO restoration_log (exhibit_id, notes, employee_id) VALUES ($1, $2, $3)`, exhibitID, "Отправлен на реставрацию", employeeID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetRestorationLog возвращает журнал реставрации
func (r *MuseumRepo) GetRestorationLog(ctx context.Context, exhibitID string) ([]models.RestorationLog, error) {
	query := `
		SELECT TO_CHAR(r.date, 'YYYY-MM-DD HH24:MI'), r.notes, emp.full_name
		FROM restoration_log r
		JOIN employees emp ON r.employee_id = emp.id
		WHERE r.exhibit_id = $1
		ORDER BY r.date DESC
	`
	rows, err := r.DB.QueryContext(ctx, query, exhibitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.RestorationLog
	for rows.Next() {
		var l models.RestorationLog
		if err := rows.Scan(&l.Date, &l.Notes, &l.EmployeeName); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// GetExhibitMovements возвращает хронологию перемещений
func (r *MuseumRepo) GetExhibitMovements(ctx context.Context, exhibitID string) ([]models.Movement, error) {
	query := `
		SELECT TO_CHAR(m.movement_date, 'YYYY-MM-DD HH24:MI'), 
		       COALESCE(lf.name, 'Неизвестно'), 
		       COALESCE(lt.name, 'Списан (Архив)'), 
		       m.reason
		FROM movements m
		LEFT JOIN locations lf ON m.from_location_id = lf.id
		LEFT JOIN locations lt ON m.to_location_id = lt.id
		WHERE m.exhibit_id = $1
		ORDER BY m.movement_date DESC
	`
	rows, err := r.DB.QueryContext(ctx, query, exhibitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []models.Movement
	for rows.Next() {
		var m models.Movement
		if err := rows.Scan(&m.Date, &m.FromLocation, &m.ToLocation, &m.Reason); err != nil {
			return nil, err
		}
		movements = append(movements, m)
	}
	return movements, nil
}

// GetEmployeeByLogin ищет сотрудника по логину для аутентификации
func (r *MuseumRepo) GetEmployeeByLogin(ctx context.Context, login string) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.QueryRowContext(ctx, "SELECT id, full_name, position, login, password_hash FROM employees WHERE login = $1", login).Scan(
		&emp.ID, &emp.FullName, &emp.Position, &emp.Login, &emp.PasswordHash,
	)
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *MuseumRepo) GetAllAuthors(ctx context.Context) ([]models.Author, error) {
	query := `SELECT id, full_name, COALESCE(TO_CHAR(birth_date, 'YYYY-MM-DD'), ''), COALESCE(TO_CHAR(death_date, 'YYYY-MM-DD'), ''), COALESCE(bio, ''), COALESCE(country, '') FROM authors ORDER BY full_name`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var authors []models.Author
	for rows.Next() {
		var a models.Author
		if err := rows.Scan(&a.ID, &a.FullName, &a.BirthDate, &a.DeathDate, &a.Bio, &a.Country); err != nil {
			return nil, err
		}
		authors = append(authors, a)
	}
	return authors, nil
}

func (r *MuseumRepo) GetAllExhibitions(ctx context.Context) ([]models.Exhibition, error) {
	query := `SELECT id, title, TO_CHAR(start_date, 'YYYY-MM-DD'), TO_CHAR(end_date, 'YYYY-MM-DD'), COALESCE(description, '') FROM exhibitions ORDER BY start_date DESC`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var exhibitions []models.Exhibition
	for rows.Next() {
		var e models.Exhibition
		if err := rows.Scan(&e.ID, &e.Title, &e.StartDate, &e.EndDate, &e.Description); err != nil {
			return nil, err
		}
		exhibitions = append(exhibitions, e)
	}
	return exhibitions, nil
}

func (r *MuseumRepo) GetAllMovements(ctx context.Context) ([]models.GlobalMovement, error) {
	query := `SELECT m.id, e.title, e.inventory_number, COALESCE(lf.name, 'Неизвестно'), COALESCE(lt.name, 'Списан (Архив)'), TO_CHAR(m.movement_date, 'YYYY-MM-DD HH24:MI'), COALESCE(m.reason, ''), emp.full_name
			  FROM movements m
			  JOIN exhibits e ON m.exhibit_id = e.id
			  LEFT JOIN locations lf ON m.from_location_id = lf.id
			  LEFT JOIN locations lt ON m.to_location_id = lt.id
			  LEFT JOIN employees emp ON m.employee_responsible_id = emp.id
			  ORDER BY m.movement_date DESC`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var movements []models.GlobalMovement
	for rows.Next() {
		var m models.GlobalMovement
		if err := rows.Scan(&m.ID, &m.ExhibitTitle, &m.InvNumber, &m.FromLoc, &m.ToLoc, &m.Date, &m.Reason, &m.Employee); err != nil {
			return nil, err
		}
		movements = append(movements, m)
	}
	return movements, nil
}

func (r *MuseumRepo) GetReports(ctx context.Context) ([]models.Report, error) {
	query := `SELECT c.name, COALESCE(c.description, ''), COUNT(ec.exhibit_id), emp.full_name
			  FROM collections c
			  LEFT JOIN exhibit_collections ec ON c.id = ec.collection_id
			  LEFT JOIN employees emp ON c.curator_id = emp.id
			  GROUP BY c.id, c.name, c.description, emp.full_name
			  ORDER BY c.name`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var reports []models.Report
	for rows.Next() {
		var rep models.Report
		if err := rows.Scan(&rep.CollectionName, &rep.Description, &rep.ExhibitCount, &rep.Curator); err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, nil
}
