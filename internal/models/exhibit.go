package models

// Exhibit представляет карточку экспоната для отправки на фронтенд
type Exhibit struct {
	ID              string `json:"id"`
	InventoryNumber string `json:"inventory_number"`
	Title           string `json:"title"`
	AuthorName      string `json:"author_name"`
	CreationDate    string `json:"creation_date"`
	Material        string `json:"material"`
	Dimensions      string `json:"dimensions"`
	LocationName    string `json:"location_name"`
	LocationType    string `json:"location_type"`
}

// MoveRequest DTO для перемещения экспоната
type MoveRequest struct {
	ExhibitID    string `json:"exhibit_id" validate:"required,uuid"`
	ToLocationID int    `json:"to_location_id" validate:"required,gt=0"`
	EmployeeID   int    `json:"employee_id" validate:"required,gt=0"`
	Reason       string `json:"reason" validate:"required,min=3"`
}

// ExhibitFilter DTO для сложной фильтрации
type ExhibitFilter struct {
	InventoryNumber string
	AuthorName      string
	Title           string
	Material        string
	LocationType    string
}

// Movement представляет запись истории перемещений
type Movement struct {
	Date         string `json:"date"`
	FromLocation string `json:"from_location"`
	ToLocation   string `json:"to_location"`
	Reason       string `json:"reason"`
}

// DecommissionRequest DTO для списания
type DecommissionRequest struct {
	EmployeeID int `json:"employee_id" validate:"required,gt=0"`
}

// Employee представляет модель сотрудника
type Employee struct {
	ID           int
	FullName     string
	Position     string
	Login        string
	PasswordHash string
}

type LoginRequest struct {
	Login    string `json:"login" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token      string `json:"token"`
	Role       string `json:"role"`
	EmployeeID int    `json:"employee_id"`
	FullName   string `json:"full_name"`
}

type Author struct {
	ID        string `json:"id"`
	FullName  string `json:"full_name"`
	BirthDate string `json:"birth_date"`
	DeathDate string `json:"death_date"`
	Bio       string `json:"bio"`
	Country   string `json:"country"`
}

type Exhibition struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Description string `json:"description"`
}

type GlobalMovement struct {
	ID           int    `json:"id"`
	ExhibitTitle string `json:"exhibit_title"`
	InvNumber    string `json:"inventory_number"`
	FromLoc      string `json:"from_location"`
	ToLoc        string `json:"to_location"`
	Date         string `json:"date"`
	Reason       string `json:"reason"`
	Employee     string `json:"employee"`
}

type Report struct {
	CollectionName string `json:"collection_name"`
	Description    string `json:"description"`
	ExhibitCount   int    `json:"exhibit_count"`
	Curator        string `json:"curator"`
}

type RestorationLog struct {
	Date         string `json:"date"`
	Notes        string `json:"notes"`
	EmployeeName string `json:"employee_name"`
}
