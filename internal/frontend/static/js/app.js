const UNIT_SECONDS = { minute: 60, hour: 3600, day: 86400 }

let secretForm = (document.getElementById("create-secret-form"))
let secretLink = (document.getElementById("secret-link"))

secretForm.addEventListener("submit", async (e) => {
  e.preventDefault()

  const formData = new FormData(e.target)
  const interval = formData.get("expiry-interval")
  const ttl_seconds = formData.get("expiry-input") * UNIT_SECONDS[interval];
  const secretText = new TextEncoder().encode(formData.get("secret"))

  const iv = window.crypto.getRandomValues(new Uint8Array(12))
  const key = await window.crypto.subtle.generateKey(
    { name: "AES-GCM", length: 256 }, true, ["encrypt", "decrypt"]);
  const cipher = await window.crypto.subtle.encrypt(
    { name: "AES-GCM", iv }, key, secretText)

  const cipherText = new Uint8Array(cipher)
  const b64Key = new Uint8Array(await window.crypto.subtle.exportKey("raw", key)).toBase64({ alphabet: "base64url", omitPadding: true })

  const payloadObj = {
    secret: cipherText.toBase64({ alphabet: "base64url", omitPadding: true }),
    iv: iv.toBase64({ alphabet: "base64url", omitPadding: true }),
    ttl_seconds: ttl_seconds
  }

  const resp = await fetch(secretForm.action, {
    method: e.target.method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payloadObj),
  })

  if (!resp.ok) {
    return
  }

  const id = (await resp.json()).id

  secretLink.querySelector("#secret-url").textContent = `${window.location.origin}/secret/${id}#${b64Key}`

  secretForm.classList.toggle("is-hidden")
  secretLink.classList.toggle("is-hidden")

})

function copyToClickboard(element) {
  const text = document.getElementById(element).textContent
  navigator.clipboard.writeText(text)
}