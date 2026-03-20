let chartInstance = null;

document.getElementById('connectForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const fileInput = document.getElementById('dbFile');
    const formData = new FormData();
    formData.append('dbfile', fileInput.files[0]);

    const res = await fetch('/api/connect', { method: 'POST', body: formData });
    const data = await res.json();
    if (res.ok) {
        alert('Успешно подключено: ' + data.file);
    } else {
        alert('Ошибка: ' + data.error);
    }
});

async function runQuery() {
    const query = document.getElementById('sqlQuery').value;
    const maskInput = document.getElementById('maskColumns').value;
    const mask = maskInput.split(',').map(s => s.trim()).filter(s => s);

    const res = await fetch('/api/query', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ query, mask })
    });
    
    const data = await res.json();
    if (!res.ok) {
        alert('Ошибка: ' + data.error);
        return;
    }

    renderTable(data);
    // Простая эвристика для графика: если 2 колонки, рисуем график
    if (data.length > 0 && Object.keys(data[0]).length === 2) {
        renderChart(data);
    }
}

function renderTable(data) {
    const table = document.getElementById('resultTable');
    table.innerHTML = '';
    if (data.length === 0) return;

    const headers = Object.keys(data[0]);
    const thead = document.createElement('thead');
    const trH = document.createElement('tr');
    headers.forEach(h => {
        const th = document.createElement('th');
        th.innerText = h;
        trH.appendChild(th);
    });
    thead.appendChild(trH);
    table.appendChild(thead);

    const tbody = document.createElement('tbody');
    data.forEach(row => {
        const tr = document.createElement('tr');
        headers.forEach(h => {
            const td = document.createElement('td');
            td.innerText = row[h];
            tr.appendChild(td);
        });
        tbody.appendChild(tr);
    });
    table.appendChild(tbody);
}

function renderChart(data) {
    const ctx = document.getElementById('dashboardChart').getContext('2d');
    const keys = Object.keys(data[0]);
    const labels = data.map(row => row[keys[0]]);
    const values = data.map(row => row[keys[1]]);

    if (chartInstance) chartInstance.destroy();

    chartInstance = new Chart(ctx, {
        type: 'bar',
        data: {
            labels: labels,
            datasets: [{
                label: keys[1],
                 values,
                backgroundColor: 'rgba(255, 255, 255, 0.5)',
                borderColor: 'rgba(255, 255, 255, 1)',
                borderWidth: 1
            }]
        },
        options: {
            scales: {
                y: { ticks: { color: 'white' }, grid: { color: 'rgba(255,255,255,0.1)' } },
                x: { ticks: { color: 'white' }, grid: { display: false } }
            },
            plugins: {
                legend: { labels: { color: 'white' } }
            }
        }
    });
}