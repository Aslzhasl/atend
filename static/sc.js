/*function sendLocation() {
  const status = document.getElementById("status");

  if (!navigator.geolocation) {
    status.textContent = "❌ Geolocation not supported";
    return;
  }

  navigator.geolocation.getCurrentPosition(
    (pos) => {
      const data = {
        latitude: pos.coords.latitude,
        longitude: pos.coords.longitude
      };

      fetch("/location", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data)
      })
      .then(res => res.text())
      .then(msg => status.textContent = "✅ " + msg)
      .catch(err => status.textContent = "❌ " + err);
    },
    (err) => {
      status.textContent = "⚠️ Permission denied or unavailable";
    }
  );
}
*/