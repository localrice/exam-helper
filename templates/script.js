const uploadArea = document.getElementById("uploadArea");
const fileInput = document.getElementById("fileInput");
const addPdfBtn = document.getElementById("addPdfBtn");
const addBox = document.getElementById("addBox");

let pdfFiles = [];

addPdfBtn.addEventListener("click", () => {
  fileInput.click();
});

addBox.addEventListener("click", () => {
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

  uploadArea.appendChild(addBox);
}
