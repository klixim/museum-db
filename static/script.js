let currentExhibitData = null; // Для хранения данных открытой карточки
let currentUser = null; // Данные авторизованного пользователя

function getAuthHeaders() {
    const token = localStorage.getItem('token');
    return {
        'Content-Type': 'application/json',
        'Authorization': token ? `Bearer ${token}` : ''
    };
}

document.addEventListener('DOMContentLoaded', () => {
    checkAuth();
    fetchExhibits();
    setupEventListeners();
    setupNavigation();
});

function checkAuth() {
    const token = localStorage.getItem('token');
    const employeeId = localStorage.getItem('employee_id');
    const fullName = localStorage.getItem('full_name');
    const role = localStorage.getItem('role');
    if (token) {
        currentUser = { token, employeeId: parseInt(employeeId), fullName, role };
        document.getElementById('user-info').innerText = `Сотрудник: ${fullName}`;
        document.getElementById('btn-show-login').style.display = 'none';
        document.getElementById('btn-logout').style.display = 'block';
    } else {
        currentUser = null;
        document.getElementById('user-info').innerText = 'Не авторизован';
        document.getElementById('btn-show-login').style.display = 'block';
        document.getElementById('btn-logout').style.display = 'none';
    }
}

async function fetchExhibits(queryString = '') {
    try {
        const response = await fetch(`/api/exhibits${queryString}`, { headers: getAuthHeaders() });
        if (response.status === 401) {
            document.getElementById('exhibits-grid').innerHTML = '<p class="error-msg">Необходимо авторизоваться для просмотра фондов.</p>';
            return;
        }
        if (!response.ok) throw new Error('Network response was not ok');
        
        const exhibits = await response.json();
        renderExhibits(exhibits);
    } catch (error) {
        console.error('Ошибка загрузки:', error);
        document.getElementById('exhibits-grid').innerHTML = 
            '<p class="error-msg">Не удалось загрузить данные из базы.</p>';
    }
}

function renderExhibits(exhibits) {
    const grid = document.getElementById('exhibits-grid');
    grid.innerHTML = ''; 

    if (exhibits.length === 0) {
        grid.innerHTML = '<p class="empty-msg">Фонд пуст.</p>';
        return;
    }

    exhibits.forEach(ex => {
        let statusColor = '#666'; // Списан (по умолчанию)
        if (ex.location_type === 'hall') statusColor = '#4CAF50'; // Зеленый - в экспозиции
        else if (ex.location_type === 'storage') statusColor = '#FFC107'; // Желтый - в хранилище
        else if (ex.location_type === 'restoration') statusColor = '#2196F3'; // Синий - реставрация

        const card = document.createElement('div');
        card.className = "card";
        card.style.borderLeft = `5px solid ${statusColor}`;
        card.dataset.id = ex.id;
        
        card.innerHTML = `
            <div class="card-header">
                <span class="inv-number">${ex.inventory_number}</span>
                <span class="status-indicator" style="color: ${statusColor}; font-size: 0.8em; float: right;">${ex.location_type || 'Списан'}</span>
            </div>
            <h3 class="card-title">${ex.title}</h3>
            <p class="card-author">Автор: <span>${ex.author_name || 'Неизвестен'}</span></p>
            
            <div class="card-details">
                <p><strong>Год:</strong> ${ex.creation_date || 'N/A'}</p>
                <p><strong>Материал:</strong> ${ex.material}</p>
                <p><strong>Размеры:</strong> ${ex.dimensions || 'N/A'}</p>
                <p><strong>Локация:</strong> ${ex.location_name}</p>
            </div>
            <button class="btn-open" data-exhibit='${JSON.stringify(ex)}'>Открыть карточку</button>
        `;
        grid.appendChild(card);
    });
}

function setupNavigation() {
    const navBtns = document.querySelectorAll('.nav-btn');
    const sections = document.querySelectorAll('.module-section');

    navBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            navBtns.forEach(b => b.classList.remove('active'));
            sections.forEach(s => s.classList.remove('active'));
            
            btn.classList.add('active');
            const target = btn.dataset.target;
            document.getElementById(target).classList.add('active');
            
            // Динамическая подгрузка данных при переходе
            if (target === 'module-funds') fetchExhibits();
            else if (target === 'module-exhibitions') fetchExhibitions();
            else if (target === 'module-movements') fetchGlobalMovements();
            else if (target === 'module-authors') fetchAuthors();
            else if (target === 'module-reports') fetchReports();
        });
    });
}

async function fetchAuthors() {
    const res = await fetch('/api/authors', { headers: getAuthHeaders() });
    if (res.ok) {
        const data = await res.json();
        document.getElementById('authors-container').innerHTML = data.map(a => `
            <div class="card">
                <h3 class="card-title">${a.full_name}</h3>
                <p class="card-details" style="margin-top: 10px;"><strong>Страна:</strong> ${a.country || 'N/A'} <br><strong>Годы жизни:</strong> ${a.birth_date || '...'} — ${a.death_date || '...'}</p>
                <p style="font-size: 0.9em; color: #4b5563;">${a.bio}</p>
            </div>
        `).join('');
    }
}

async function fetchExhibitions() {
    const res = await fetch('/api/exhibitions', { headers: getAuthHeaders() });
    if (res.ok) {
        const data = await res.json();
        document.getElementById('exhibitions-container').innerHTML = data.map(e => `
            <div class="card" style="border-left: 4px solid #8b5cf6;">
                <h3 class="card-title">${e.title}</h3>
                <p class="card-details" style="margin-top: 10px;"><strong>Период:</strong> ${e.start_date} — ${e.end_date}</p>
                <p style="font-size: 0.9em; color: #4b5563;">${e.description}</p>
            </div>
        `).join('');
    }
}

async function fetchGlobalMovements() {
    const res = await fetch('/api/movements/all', { headers: getAuthHeaders() });
    if (res.ok) {
        const data = await res.json();
        document.querySelector('#all-movements-table tbody').innerHTML = data.map(m => `
            <tr><td>${m.date}</td><td><strong>${m.inventory_number}</strong><br><span style="font-size:0.85em; color:#666;">${m.exhibit_title}</span></td>
            <td>${m.from_location}</td><td>${m.to_location}</td><td>${m.reason}</td><td>${m.employee}</td></tr>
        `).join('');
    }
}

async function fetchReports() {
    const res = await fetch('/api/reports', { headers: getAuthHeaders() });
    if (res.ok) {
        const data = await res.json();
        document.querySelector('#reports-table tbody').innerHTML = data.map(r => `
            <tr><td><strong>${r.collection_name}</strong></td><td>${r.description}</td>
            <td>${r.exhibit_count} шт.</td><td>${r.curator}</td></tr>
        `).join('');
    }
}

function setupEventListeners() {
    const filterForm = document.getElementById('filter-form');
    if (filterForm) {
        filterForm.addEventListener('submit', (e) => {
            e.preventDefault();
            const params = new URLSearchParams(new FormData(filterForm));
            fetchExhibits('?' + params.toString());
        });
    }

    // Авторизация
    const loginModal = document.getElementById('login-modal');
    document.getElementById('btn-show-login').addEventListener('click', () => {
        loginModal.style.display = 'block';
    });
    document.querySelector('.close-login-modal').addEventListener('click', () => {
        loginModal.style.display = 'none';
    });
    document.getElementById('btn-logout').addEventListener('click', () => {
        localStorage.clear();
        checkAuth();
        fetchExhibits();
    });

    document.getElementById('login-form').addEventListener('submit', async (e) => {
        e.preventDefault();
        const formData = new FormData(e.target);
        const res = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(Object.fromEntries(formData))
        });
        if (res.ok) {
            const data = await res.json();
            localStorage.setItem('token', data.token);
            localStorage.setItem('employee_id', data.employee_id);
            localStorage.setItem('full_name', data.full_name);
            localStorage.setItem('role', data.role);
            loginModal.style.display = 'none';
            checkAuth();
            fetchExhibits();
        } else {
            const errPanel = document.getElementById('login-error');
            errPanel.innerText = 'Неверный логин или пароль';
            errPanel.style.display = 'block';
        }
    });

    const grid = document.getElementById('exhibits-grid');
    if (grid) {
        grid.addEventListener('click', (event) => {
            if (event.target.classList.contains('btn-open')) {
                const ex = JSON.parse(event.target.dataset.exhibit);
                openModal(ex);
            }
        });
    }

    // Модальное окно и вкладки
    const modal = document.getElementById('exhibit-modal');
    document.querySelector('.close-modal').onclick = () => modal.style.display = "none";
    window.onclick = (e) => { if (e.target == modal) modal.style.display = "none"; }

    document.querySelectorAll('.tab-link').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.tab-link').forEach(b => b.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            btn.classList.add('active');
            document.getElementById(btn.dataset.tab).classList.add('active');
        });
    });

    // Действия в карточке
    document.getElementById('btn-export-pdf').addEventListener('click', () => {
        if(!currentExhibitData) return;
        window.open(`/api/exhibits/pdf?id=${currentExhibitData.id}`);
    });

    document.getElementById('btn-decommission').addEventListener('click', async () => {
        if(!currentExhibitData || !currentUser) return alert('Требуется авторизация');
        if(currentUser.role === 'guide' || currentUser.role === 'researcher') return alert('У вас нет прав на списание');
        
        if(confirm(`Вы уверены, что хотите списать экспонат "${currentExhibitData.title}"?`)) {
            try {
                const res = await fetch(`/api/exhibits/decommission?id=${currentExhibitData.id}`, {
                    method: 'POST', headers: getAuthHeaders(),
                    body: JSON.stringify({ employee_id: currentUser.employeeId })
                });
                if(res.ok) { 
                    alert('Успешно списано'); 
                    modal.style.display = 'none'; 
                    fetchExhibits(); 
                } else { 
                    const err = await res.json(); 
                    alert('Ошибка: ' + (err.error || 'Неизвестная ошибка')); 
                }
            } catch (e) {
                alert('Ошибка соединения: ' + e.message);
            }
        }
    });

    document.getElementById('btn-move').addEventListener('click', async () => {
        if(!currentExhibitData || !currentUser) return alert('Требуется авторизация');
        if(currentUser.role === 'guide' || currentUser.role === 'researcher') return alert('У вас нет прав на перемещение');
        
        const newLoc = prompt("Введите ID нового места хранения (например, 1 или 2):");
        if(newLoc) {
            const parsedLoc = parseInt(newLoc);
            if (isNaN(parsedLoc) || parsedLoc <= 0) return alert('Введен некорректный ID локации');
            
            try {
                const res = await fetch('/api/exhibits/move', {
                    method: 'POST', headers: getAuthHeaders(),
                    body: JSON.stringify({ exhibit_id: currentExhibitData.id, to_location_id: parsedLoc, employee_id: currentUser.employeeId, reason: "Плановое перемещение" })
                });
                if(res.ok) { 
                    alert('Успешно перемещено'); 
                    modal.style.display = 'none'; 
                    fetchExhibits(); 
                } else { 
                    const err = await res.json();
                    alert('Ошибка перемещения: ' + (err.error || err.details || 'Неизвестная ошибка')); 
                }
            } catch (e) {
                alert('Ошибка соединения: ' + e.message);
            }
        }
    });

    document.getElementById('btn-restoration').addEventListener('click', async () => {
        if(!currentExhibitData || !currentUser) return alert('Требуется авторизация');
        if(currentUser.role === 'guide' || currentUser.role === 'researcher') return alert('У вас нет прав на перемещение');
        
        if(confirm(`Отправить экспонат "${currentExhibitData.title}" на реставрацию?`)) {
            try {
                const res = await fetch(`/api/exhibits/restoration?id=${currentExhibitData.id}`, {
                    method: 'POST', headers: getAuthHeaders(),
                    body: JSON.stringify({ employee_id: currentUser.employeeId })
                });
                if(res.ok) { 
                    alert('Успешно отправлено на реставрацию'); 
                    modal.style.display = 'none'; 
                    fetchExhibits(); 
                } else { 
                    const err = await res.json();
                    alert('Ошибка: ' + (err.error || err.details || 'Неизвестная ошибка')); 
                }
            } catch (e) {
                alert('Ошибка соединения: ' + e.message);
            }
        }
    });

    document.getElementById('btn-restore').addEventListener('click', async () => {
        if(!currentExhibitData || !currentUser) return alert('Требуется авторизация');
        if(currentUser.role === 'guide' || currentUser.role === 'researcher') return alert('У вас нет прав на восстановление');
        
        if(confirm(`Восстановить экспонат "${currentExhibitData.title}" в хранилище?`)) {
            try {
                const res = await fetch(`/api/exhibits/restore?id=${currentExhibitData.id}`, {
                    method: 'POST', headers: getAuthHeaders(),
                    body: JSON.stringify({ employee_id: currentUser.employeeId })
                });
                if(res.ok) { 
                    alert('Успешно восстановлено'); 
                    modal.style.display = 'none'; 
                    fetchExhibits(); 
                } else { 
                    const err = await res.json(); 
                    alert('Ошибка: ' + (err.error || 'Неизвестная ошибка')); 
                }
            } catch (e) {
                alert('Ошибка соединения: ' + e.message);
            }
        }
    });
}

async function openModal(ex) {
    currentExhibitData = ex;
    document.getElementById('modal-title').innerText = `${ex.inventory_number} — ${ex.title}`;
    document.getElementById('modal-details').innerHTML = `
        <p><strong>Автор:</strong> ${ex.author_name}</p>
        <p><strong>Материал:</strong> ${ex.material}</p>
        <p><strong>Размеры:</strong> ${ex.dimensions}</p>
        <p><strong>Текущая локация:</strong> ${ex.location_name || 'Списан (в архиве)'}</p>
    `;

    // Скрываем кнопки для пользователей без прав
    if (currentUser && currentUser.role !== 'guide' && currentUser.role !== 'researcher') {
        if (!ex.location_name) {
            // Экспонат списан
            document.getElementById('btn-move').style.display = 'none';
            document.getElementById('btn-restoration').style.display = 'none';
            document.getElementById('btn-decommission').style.display = 'none';
            document.getElementById('btn-restore').style.display = 'inline-block';
        } else {
            // Экспонат в наличии
            document.getElementById('btn-move').style.display = 'inline-block';
            document.getElementById('btn-restoration').style.display = 'inline-block';
            document.getElementById('btn-decommission').style.display = 'inline-block';
            document.getElementById('btn-restore').style.display = 'none';
        }
    } else {
        document.getElementById('btn-move').style.display = 'none';
        document.getElementById('btn-restoration').style.display = 'none';
        document.getElementById('btn-decommission').style.display = 'none';
        document.getElementById('btn-restore').style.display = 'none';
    }

    // Загрузка истории
    const tBody = document.querySelector('#history-table tbody');
    tBody.innerHTML = '<tr><td colspan="4">Загрузка...</td></tr>';
    document.getElementById('exhibit-modal').style.display = 'block';

    try {
        const res = await fetch(`/api/exhibits/movements?id=${ex.id}`, { headers: getAuthHeaders() });
        const movements = await res.json();
        tBody.innerHTML = '';
        if (movements.length === 0) {
            tBody.innerHTML = '<tr><td colspan="4">История пуста.</td></tr>';
        } else {
            movements.forEach(m => {
                tBody.innerHTML += `<tr><td>${m.date}</td><td>${m.from_location}</td><td>${m.to_location}</td><td>${m.reason}</td></tr>`;
            });
        }
    } catch(e) { tBody.innerHTML = '<tr><td colspan="4">Ошибка загрузки истории</td></tr>'; }

    // Загрузка истории реставрации
    const resTab = document.getElementById('tab-restoration');
    resTab.innerHTML = '<p>Загрузка...</p>';
    try {
        const res2 = await fetch(`/api/exhibits/restoration_log?id=${ex.id}`, { headers: getAuthHeaders() });
        const logs = await res2.json();
        if (logs.length === 0) {
            resTab.innerHTML = '<p>Журнал реставрации пуст.</p>';
        } else {
            let html = '<table class="data-table" style="width:100%; border-collapse: collapse;"><thead><tr><th>Дата</th><th>Сотрудник</th><th>Запись</th></tr></thead><tbody>';
            logs.forEach(l => {
                html += `<tr><td style="border: 1px solid #ddd; padding: 8px;">${l.date}</td><td style="border: 1px solid #ddd; padding: 8px;">${l.employee_name}</td><td style="border: 1px solid #ddd; padding: 8px;">${l.notes}</td></tr>`;
            });
            html += '</tbody></table>';
            resTab.innerHTML = html;
        }
    } catch(e) {
        resTab.innerHTML = '<p>Ошибка загрузки журнала реставрации.</p>';
    }
}
