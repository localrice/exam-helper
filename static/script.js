const uploadArea = document.getElementById("uploadArea");
const fileInput = document.getElementById("fileInput");
const addPdfBtn = document.getElementById("addPdfBtn");
const generateBtn = document.getElementById("generateBtn");
const form = document.getElementById("uploadForm");
const output = document.getElementById("output");

let pdfFiles = [];

marked.setOptions({ breaks: true });

addPdfBtn.addEventListener("click", () => {
  fileInput.click();
});

fileInput.addEventListener("change", () => {
  for (let file of fileInput.files) {
    pdfFiles.push(file);
  }
  renderPreviews();
  fileInput.value = "";
});

function renderPreviews() {
  uploadArea.innerHTML = "";

  pdfFiles.forEach((file, index) => {
    const card = document.createElement("div");
    card.className = "pdf-card";

    const img = document.createElement("img");
    img.src = "https://cdn-icons-png.flaticon.com/512/337/337946.png";
    img.onclick = () => {
      const url = URL.createObjectURL(file);
      window.open(url, "_blank");
    };

    const name = document.createElement("div");
    name.className = "pdf-name";
    name.textContent = file.name;

    const del = document.createElement("button");
    del.className = "delete-btn";
    del.textContent = "X";
    del.onclick = (e) => {
      e.stopPropagation();
      pdfFiles.splice(index, 1);
      renderPreviews();
    };

    card.appendChild(del);
    card.appendChild(img);
    card.appendChild(name);
    uploadArea.appendChild(card);
  });

  uploadArea.appendChild(addPdfBtn);
  // `document.getElementById("generateBtn")` returns null after
  // `uploadArea.innerHTML = ""` because the node is removed from DOM.
  // Use the captured `generateBtn` reference if available; otherwise
  // create a new button as a fallback.
  if (generateBtn) {
    uploadArea.appendChild(generateBtn);
  } else {
    const btn = document.createElement("button");
    btn.id = "generateBtn";
    btn.textContent = "Generate";
    uploadArea.appendChild(btn);
  }
}


form.addEventListener("submit", async (e) => {
  e.preventDefault();

  if (pdfFiles.length === 0) {
    output.textContent = "Please upload at least one PDF.";
    return;
  }

  output.textContent = "Processing PDFs...";

  const formData = new FormData();
  pdfFiles.forEach(file => formData.append("pyqs", file));

  try {
    const res = await fetch("/generate", {
      method: "POST",
      body: formData
    });

    const data = await res.json();

    if (data.error) {
      output.textContent = "Error: " + data.error;
    } else {
      output.innerHTML = marked.parse(data.questions);
    }
  } catch (err) {
    output.textContent = "Request failed: " + err.message;
  }
});
