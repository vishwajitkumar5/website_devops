// Load Programs
async function loadPrograms() {
  const res = await fetch("http://localhost:8080/api/programs");
  const programs = await res.json();
  const container = document.getElementById("programsList");
  container.innerHTML = "";
  programs.forEach(p => {
    const div = document.createElement("div");
    div.className = "program-card";
    div.innerHTML = `<h3>${p.name}</h3><p>${p.description}</p><span>Duration: ${p.duration}</span>`;
    container.appendChild(div);
  });
}
document.addEventListener("DOMContentLoaded", loadPrograms);

// Contact Form Submission
document.getElementById("contactForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const formData = {
    name: e.target.name.value,
    email: e.target.email.value,
    message: e.target.message.value
  };
  const res = await fetch("http://localhost:8080/api/contact", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(formData)
  });
  const data = await res.json();
  document.getElementById("contactResponse").innerText = res.ok ? "✅ Message Sent!" : "❌ Error: " + data.error;
});

// Admission Form Submission
document.getElementById("admissionForm").addEventListener("submit", async (e) => {
  e.preventDefault();
  const formData = {
    name: e.target.name.value,
    email: e.target.email.value,
    course: e.target.course.value
  };
  const res = await fetch("http://localhost:8080/api/admissions", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(formData)
  });
  const data = await res.json();
  document.getElementById("admissionResponse").innerText = res.ok ? "✅ Application Submitted!" : "❌ Error: " + data.error;
});
