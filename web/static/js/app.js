// JavaScript hanya membantu penghitung karakter. GET/POST tetap dikirim ke server.
const content = document.querySelector('#content');
const counter = document.querySelector('#character-count');
if (content && counter) {
  content.setAttribute('aria-describedby', 'content-help');
  const updateCount = () => {
    // Mengikuti hitungan Unicode code point pada backend, bukan panjang UTF-16.
    const length = Array.from(content.value).length;
    counter.textContent = `${length} / 280`;
    counter.classList.toggle('over-limit', length > 280);
    content.setCustomValidity(length > 280 ? 'Catatan maksimal 280 karakter.' : '');
  };
  content.addEventListener('input', updateCount);
  updateCount();
}
