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
      /artikel terbit, tetapi gambar gagal diunduh/i.test(result)
    ) {
      console.log('Artikel berhasil diterbitkan.');

      // 6. Ambil tautan Edit Artikel
      const editLink = status.locator('a').filter({
        hasText: /edit artikel/i
      }).first();

      await editLink.waitFor({
        state: 'visible',
        timeout: 15000
      });

      const editUrl = await editLink.getAttribute('href');

      if (!editUrl) {
        throw new Error('Tautan Edit Artikel tidak ditemukan.');
      }

      const parsedUrl = new URL(editUrl, page.url());

      if (
        parsedUrl.origin !== 'https://lkazex.web.id' ||
        !parsedUrl.pathname.includes('/wp-admin/')
      ) {
        throw new Error('URL Edit Artikel tidak valid.');
      }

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

    } else if (/sumber artikel sudah pernah diterbitkan/i.test(result)) {
      console.log('Artikel duplikat. Tidak perlu menyimpan ulang.');

    } else {
      throw new Error(result);
    }

    console.log('Proses WordPress selesai.');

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
