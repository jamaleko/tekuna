const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({
    headless: true
  });

  const page = await browser.newPage();

  page.setDefaultTimeout(45000);

  try {
    // 1. Login ke WordPress
    console.log('Membuka halaman login WordPress...');

    await page.goto('https://lkazex.web.id/wp-login.php', {
      waitUntil: 'domcontentloaded',
      timeout: 60000
    });

    await page.locator('#user_login').fill(process.env.WP_USERNAME);
    await page.locator('#user_pass').fill(process.env.WP_PASSWORD);
    await page.locator('#wp-submit').click();

    await page.waitForURL('**/wp-admin/**', {
      timeout: 60000
    });

    console.log('Login WordPress berhasil.');

    // 2. Buka halaman plugin LKazex
    await page.goto(
      'https://lkazex.web.id/wp-admin/admin.php?page=lkazex-import-txt',
      {
        waitUntil: 'domcontentloaded',
        timeout: 60000
      }
    );

    const button = page.locator('#lkazex-run-workflow');
    const status = page.locator('#lkazex-workflow-status');

    await button.waitFor({
      state: 'visible',
      timeout: 60000
    });

    // 3. Tekan tombol untuk memulai workflow
    console.log('Menekan tombol LKazex...');

    await button.click();

    // 4. Tunggu sampai WordPress selesai menerbitkan artikel
    await page.waitForFunction(() => {
      const text = document.querySelector(
        '#lkazex-workflow-status'
      )?.innerText || '';

      return (
        /artikel berhasil diterbitkan/i.test(text) ||
        /artikel terbit, tetapi gambar gagal diunduh/i.test(text) ||
        /sumber artikel sudah pernah diterbitkan/i.test(text) ||
        /workflow selesai dengan hasil/i.test(text) ||
        /gagal menghubungi github/i.test(text) ||
        /tidak dapat membaca status workflow/i.test(text) ||
        /sesi workflow tidak ditemukan/i.test(text) ||
        /workflow belum selesai setelah 28 menit/i.test(text)
      );
    }, null, {
      timeout: 30 * 60 * 1000,
      polling: 3000
    });

    // 5. Baca hasil akhir
    const result = await status.innerText();

    console.log('HASIL AKHIR:', result);

    if (
      /artikel berhasil diterbitkan/i.test(result) ||
      /artikel terbit, tetapi gambar gagal diunduh/i.test(result) ||
      /sumber artikel sudah pernah diterbitkan/i.test(result)
    ) {
      console.log('Proses WordPress selesai.');
    } else {
      throw new Error(result);
    }

  } catch (error) {
    console.error('AUTO PUBLISH GAGAL:', error);

    await page.screenshot({
      path: 'lkazex-error.png',
      fullPage: true
    }).catch(() => {});

    process.exitCode = 1;

  } finally {
    await browser.close();
  }
})();
