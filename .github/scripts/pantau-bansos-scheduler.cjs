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

    // 2. Buka halaman Pantau Bansos
    await page.goto(
      'https://lkazex.web.id/wp-admin/admin.php?page=lkazex-pantau-bansos',
      {
        waitUntil: 'domcontentloaded',
        timeout: 60000
      }
    );

    const button = page.locator('#lkazex-pantau-start');
    const status = page.locator('#lkazex-pantau-status');

    await button.waitFor({
      state: 'visible',
      timeout: 60000
    });

    if (await button.isDisabled()) {
      console.log('Tidak ada keyword Pantau Bansos yang belum diterbitkan.');
      return;
    }

    // 3. Mulai workflow
    console.log('Menekan tombol Pantau Bansos...');

    await button.click();

    // 4. Tunggu status akhir
    await page.waitForFunction(() => {
      const text = document.querySelector(
        '#lkazex-pantau-status'
      )?.innerText || '';

      return (
        /berhasil diterbitkan/i.test(text) ||
        /workflow gagal|gagal|waktu tunggu habis|tidak memiliki izin|tidak ada keyword/i.test(text)
      );
    }, null, {
      timeout: 30 * 60 * 1000,
      polling: 3000
    });

    
    // 5. Baca hasil penerbitan
    const result = await status.innerText();

    console.log('HASIL AKHIR:', result);

    if (!/berhasil diterbitkan/i.test(result)) {
      throw new Error(result);
    }

    console.log('Artikel berhasil diterbitkan.');

    // Ambil tautan Edit Artikel langsung dari HTML
    const editLink = status.locator('a').filter({
      hasText: /edit artikel/i
    }).first();

    await editLink.waitFor({
      state: 'visible',
      timeout: 30000
    });

    const editHref = await editLink.getAttribute('href');

    if (!editHref) {
      throw new Error('URL Edit Artikel tidak ditemukan.');
    }

    const parsedUrl = new URL(editHref, page.url());

    if (
      parsedUrl.origin !== 'https://lkazex.web.id' ||
      !parsedUrl.pathname.includes('/wp-admin/')
    ) {
      throw new Error('URL Edit Artikel tidak valid: ' + parsedUrl.href);
    }

    console.log('URL Edit Artikel ditemukan:', parsedUrl.href);

    // 6. Buka halaman edit artikel
    console.log('Membuka halaman edit artikel...');

    await page.goto(parsedUrl.href, {
      waitUntil: 'domcontentloaded',
      timeout: 60000
    });

    // 7. Buka halaman edit artikel
    console.log('Membuka halaman edit artikel...');

    await page.goto(parsedUrl.href, {
      waitUntil: 'domcontentloaded',
      timeout: 60000
    });

    // 8. Tunggu editor WordPress siap
    console.log('Menunggu editor WordPress...');

    await page.locator('#editor').waitFor({
      state: 'visible',
      timeout: 60000
    });

    // 9. Tunggu panel Yoast SEO
    console.log('Menunggu panel Yoast SEO...');

    const yoastPanel = page.locator(
      '#yoast-seo-metabox, .yoast'
    ).first();

    await yoastPanel.waitFor({
      state: 'visible',
      timeout: 60000
    });

    // Gulir ke panel Yoast
    await yoastPanel.scrollIntoViewIfNeeded();

    // Tunggu JavaScript Yoast memproses halaman
    await page.waitForTimeout(10000);

    console.log('Panel Yoast selesai dimuat.');

    // 10. Kembali ke bagian atas editor
    await page.locator('#editor').scrollIntoViewIfNeeded();

    // Cari tombol Update Gutenberg
    const updateButton = page.locator(
      'button.editor-post-publish-button, button.editor-post-publish-button__button'
    ).first();

    await updateButton.waitFor({
      state: 'visible',
      timeout: 60000
    });

    console.log('Tombol Update ditemukan.');

    await updateButton.click();

    // 11. Tunggu penyimpanan selesai
    console.log('Menunggu artikel selesai diperbarui...');

    await page.waitForFunction(() => {
      const notices = document.querySelectorAll(
        '.components-snackbar__content, .components-notice__content'
      );

      return Array.from(notices).some(el =>
        /updated|published|berhasil diperbarui|telah diperbarui/i.test(
          el.innerText
        )
      );
    }, null, {
      timeout: 60000
    });

    console.log('Artikel berhasil disimpan ulang.');
    console.log('Proses pembaruan Yoast selesai.');
    console.log('Proses Pantau Bansos selesai.');

  } catch (error) {
    console.error('PANTAU BANSOS GAGAL:', error);

    await page.screenshot({
      path: 'pantau-bansos-error.png',
      fullPage: true
    }).catch(() => {});

    process.exitCode = 1;

  } finally {
    await browser.close();
  }
})();
