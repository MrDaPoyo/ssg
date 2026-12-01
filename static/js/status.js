var statusEl = document.getElementById("status")
var container = document.getElementById("status-container")

fetch("/status.txt").then(async response => {
    statusEl.textContent = await response.text();
    container.hidden = false
});
