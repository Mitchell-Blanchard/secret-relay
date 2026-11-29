const UNIT_SECONDS = { minute: 60, hour: 3600, day: 86400 }

let secretForm = (document.getElementById("create-secret-form"))

secretForm.addEventListener("submit", async (e) => {
  e.preventDefault()
  const formData = new FormData(e.target)

  const interval = formData.get("expiry-interval")
  const ttl_seconds = formData.get("expiry-input") * UNIT_SECONDS[interval];

  const payloadObj = {
    secret: formData.get("secret"),
    ttl_seconds: ttl_seconds
  }

  resp = await fetch(secretForm.action, {
    method: e.target.method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payloadObj),
  })

  if (!resp.ok) {
    return
  }

  const key = resp.json()

})