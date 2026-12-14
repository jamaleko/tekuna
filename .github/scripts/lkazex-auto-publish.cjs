
const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();

  try {
    // Login WordPress
    await page.goto('https://lkazex.web.id/wp-login.php');

    await page.locator('#user_login').fill(process.env.WP_USERNAME);
    await page.locator('#user_pass').fill(process.env.WP_PASSWORD);
    await page.locator('#wp-submit').click();

    await page.waitForURL('**/wp-admin/**', { timeout: 30000 });

    // Buka halaman plugin LKazex
    await page.goto(
      'https://lkazex.web.id/wp-admin/admin.php?page=lkazex-import-txt'
    );

    const button = page.locator('#lkazex-run-workflow');
    await button.waitFor({ state: 'visible', timeout: 30000 });

    console.log('Menekan tombol LKazex...');
    await button.click();

    // Tunggu sampai proses WordPress selesai
    await page.waitForFunction(() => {
      const text = document.querySelector(
        '#lkazex-workflow-status'
      )?.innerText || '';

      return /berhasil diterbitkan|sudah pernah diterbitkan|tidak ada artikel baru|workflow sebelumnya masih berjalan|workflow selesai dengan hasil|gagal menghubungi github|tidak dapat membaca status workflow/i.test(text);
    }, { timeout: 29 * 60 * 1000 });

    const result = await page.locator(
      '#lkazex-workflow-status'
    ).innerText();

    console.log('Hasil:', result);

    if (/berhasil diterbitkan|sudah pernah diterbitkan|tidak ada artikel baru|workflow sebelumnya masih berjalan/i.test(result)) {
      console.log('Proses selesai atau tidak ada berita baru.');
    } else {
      throw new Error(result);
    }

  } catch (error) {
    console.error(error);
    await page.screenshot({
      path: 'lkazex-error.png',
      fullPage: true
    }).catch(() => {});
    process.exitCode = 1;
  } finally {
    await browser.close();
  }
})();
