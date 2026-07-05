const input = document.getElementById("urls");
const button = document.getElementById("checkBtn");
const tbody = document.querySelector("#results tbody");

const canvas = document.getElementById("chart");
const ctx = canvas.getContext("2d");

let selectedUrl = null;

// --------------------
// история latency
// --------------------
const history = {};

function addToHistory(item) {
    if (!history[item.url]) {
        history[item.url] = [];
    }

    history[item.url].push({
        time: Date.now(),
        latency: item.latency_ms
    });

    if (history[item.url].length > 20) {
        history[item.url].shift();
    }
}

// --------------------
// график
// --------------------
function drawChart(url) {
    const points = history[url];
    if (!points || points.length === 0) return;

    ctx.clearRect(0, 0, canvas.width, canvas.height);

    const max = Math.max(...points.map(p => p.latency)) || 1;
    const step = canvas.width / (points.length - 1 || 1);

    ctx.beginPath();

    points.forEach((p, i) => {
        const x = i * step;
        const y = canvas.height - (p.latency / max) * canvas.height;

        if (i === 0) ctx.moveTo(x, y);
        else ctx.lineTo(x, y);
    });

    ctx.strokeStyle = "#3b82f6";
    ctx.lineWidth = 2;
    ctx.stroke();
}

// --------------------
// таблица
// --------------------
function renderTable(data) {
    tbody.innerHTML = "";

    data.forEach(item => {
        const row = document.createElement("tr");

        // URL колонка
        const urlTd = document.createElement("td");
        urlTd.textContent = item.url;
        urlTd.style.cursor = "pointer";

        // latency колонка
        const latencyTd = document.createElement("td");
        latencyTd.textContent = item.latency_ms ? `${item.latency_ms} ms` : "-";

        // status колонка
        const statusTd = document.createElement("td");
        statusTd.textContent = item.reachable ? "ONLINE" : "DOWN";
        statusTd.className = item.reachable ? "status-ok" : "status-bad";

        // клик по URL
        urlTd.addEventListener("click", () => {
            selectedUrl = item.url;
            drawChart(selectedUrl);
        });

        // выделение выбранного URL
        if (item.url === selectedUrl) {
            row.style.background = "#1f2937";
        }

        row.appendChild(urlTd);
        row.appendChild(latencyTd);
        row.appendChild(statusTd);

        tbody.appendChild(row);
    });
}

// --------------------
// загрузка данных
// --------------------
async function loadData() {
    const urls = encodeURIComponent(input.value);

    const response = await fetch(`/batch?urls=${urls}`);
    const data = await response.json();

    // сохраняем историю
    data.forEach(addToHistory);

    // дефолтный выбранный URL
    if (!selectedUrl && data.length > 0) {
        selectedUrl = data[0].url;
    }

    renderTable(data);

    // рисуем график
    if (selectedUrl) {
        drawChart(selectedUrl);
    }
}

// --------------------
// кнопка + автообновление
// --------------------
button.addEventListener("click", () => {
    loadData();

    setInterval(loadData, 5000);
});