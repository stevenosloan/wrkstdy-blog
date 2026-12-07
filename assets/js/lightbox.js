// Opens photos in a mosaic full screen, with the arrow keys (or the buttons)
// stepping through the rest of that mosaic. Only included on pages that have
// one. Without it, each photo's link still opens the photo on its own.

const dialog = document.createElement("dialog");
dialog.className = "lightbox";
dialog.innerHTML = `
  <div class="lightbox-photo"></div>
  <p class="lightbox-count" aria-live="polite"></p>
  <button type="button" class="lightbox-prev" aria-label="Previous photo">‹</button>
  <button type="button" class="lightbox-next" aria-label="Next photo">›</button>
  <button type="button" class="lightbox-close" aria-label="Close">×</button>`;
document.body.append(dialog);

const slot = dialog.querySelector(".lightbox-photo");
const count = dialog.querySelector(".lightbox-count");
let items = [];
let index = 0;

// show puts a copy of the photo's <picture> in the dialog, sized for the
// screen instead of the column, so the browser picks its largest file.
function show(i) {
  index = (i + items.length) % items.length;
  const pic = items[index].querySelector("picture, img").cloneNode(true);
  for (const el of [pic, ...pic.querySelectorAll("img, source")]) {
    if (el.hasAttribute("sizes")) el.setAttribute("sizes", "100vw");
  }
  const img = pic.matches("img") ? pic : pic.querySelector("img");
  img.loading = "eager";
  slot.replaceChildren(pic);
  count.textContent = items.length > 1 ? `${index + 1} of ${items.length}` : "";
  dialog.classList.toggle("lightbox-single", items.length < 2);
}

document.addEventListener("click", (e) => {
  const link = e.target.closest(".mosaic-item");
  // Leave cmd-, ctrl-, and shift-clicks to the browser, to open a new tab.
  if (!link || e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
  e.preventDefault();
  items = [...link.closest(".mosaic").querySelectorAll(".mosaic-item")];
  show(items.indexOf(link));
  dialog.showModal();
});

dialog.querySelector(".lightbox-prev").addEventListener("click", () => show(index - 1));
dialog.querySelector(".lightbox-next").addEventListener("click", () => show(index + 1));
dialog.querySelector(".lightbox-close").addEventListener("click", () => dialog.close());

// A click on the backdrop, or the empty space around the photo, closes it.
dialog.addEventListener("click", (e) => {
  if (e.target === dialog || e.target === slot) dialog.close();
});

dialog.addEventListener("keydown", (e) => {
  if (e.key === "ArrowLeft") show(index - 1);
  else if (e.key === "ArrowRight") show(index + 1);
});

dialog.addEventListener("close", () => slot.replaceChildren());
