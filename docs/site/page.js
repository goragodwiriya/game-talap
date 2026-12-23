{
  // กดภาพในตลับเพื่อดูใหญ่ ถ้าไม่มีสคริปต์ ลิงก์จะเปิดไฟล์ภาพแทน
  const d = document.getElementById('view'), big = d.querySelector('img');
  for (const a of document.querySelectorAll('.scr')) a.addEventListener('click', e => {
    if (!d.showModal || e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    big.src = a.href;
    big.alt = a.firstElementChild.alt;
    d.showModal();
  });
  d.addEventListener('click', () => d.close());

  // กดตัวละครแล้วกระโดด
  for (const b of document.querySelectorAll('.who')) {
    b.addEventListener('click', () => { b.classList.remove('jump'); void b.offsetWidth; b.classList.add('jump'); });
    b.addEventListener('animationend', () => b.classList.remove('jump'));
  }

  // เครื่อง Linux ให้ปุ่ม Linux เด่นแทน
  if (/Linux/.test(navigator.userAgent) && !/Android/.test(navigator.userAgent)) {
    for (const b of document.querySelectorAll('.go .btn')) b.classList.toggle('gold', b.dataset.os === 'linux');
  }
}
