package database

import (
	"time"

	"enmproperty/backend/models"
)

// legalSeedItem adalah isi awal satu halaman legal. Teksnya menjadi
// `default_content_html` sehingga fitur "Kembalikan ke Default" selalu dapat
// memulihkan versi asli.
type legalSeedItem struct {
	Slug      string
	Title     string
	Content   string
	TitleEN   string
	ContentEN string
}

// legalSeeds memuat isi bawaan ketiga halaman legal. Dipakai untuk mengisi
// database saat pertama kali dijalankan (bila slug belum ada).
var legalSeeds = []legalSeedItem{
	{
		Slug:    models.LegalSlugAgreement,
		Title:   "Agreement (Syarat dan Ketentuan Penggunaan)",
		TitleEN: "Agreement (Terms and Conditions of Use)",
		Content: `<p>Selamat datang di enmproperty.com ("ENM Property", "kami"). Dengan mengakses, mendaftar, atau menggunakan website dan layanan kami, Anda ("Pengguna" atau "Penyewa") menyatakan telah membaca, memahami, dan menyetujui seluruh ketentuan di bawah ini. Jika Anda tidak setuju, mohon hentikan penggunaan website ini.</p>
<h2>1. Peran ENM Property</h2>
<p>ENM Property adalah perantara yang mempertemukan Penyewa dengan pemilik atau pengelola villa/properti. Kami menampilkan informasi properti, membantu proses pemesanan, dan menjadi penghubung komunikasi. Properti dimiliki, dikelola, dan dioperasikan oleh pemilik atau pengelola masing-masing, bukan oleh ENM Property.</p>
<h2>2. Pemesanan dan Pembayaran</h2>
<ul>
<li>Pemesanan dianggap sah setelah dikonfirmasi oleh ENM Property dan/atau pemilik properti.</li>
<li>Pembayaran dilakukan hanya melalui rekening resmi atas nama ENM Property atau pihak yang kami umumkan di website/kontak resmi kami.</li>
<li>Harga, ketersediaan, dan fasilitas dapat berubah sewaktu-waktu sebelum pemesanan dikonfirmasi.</li>
<li>Kebijakan pembatalan, perubahan jadwal, dan pengembalian dana (refund) mengikuti ketentuan yang disampaikan saat pemesanan.</li>
</ul>
<h2>3. Kewajiban Penyewa</h2>
<p>Penyewa wajib:</p>
<ul>
<li>Memberikan data yang benar, lengkap, dan dapat dihubungi.</li>
<li>Menggunakan properti sesuai peruntukan, kapasitas, dan aturan (house rules) yang berlaku.</li>
<li>Menjaga ketertiban, kebersihan, dan keamanan properti serta menghormati lingkungan sekitar.</li>
<li>Menjaga barang pribadi miliknya sendiri selama menginap.</li>
<li>Mengganti kerugian atas kerusakan atau kehilangan fasilitas properti yang disebabkan oleh Penyewa, tamunya, atau pihak yang ia bawa.</li>
<li>Tidak menggunakan properti untuk kegiatan yang melanggar hukum.</li>
</ul>
<h2>4. Larangan</h2>
<p>Pengguna dilarang menyalahgunakan website, mencoba membobol sistem, menyebarkan konten palsu atau menyesatkan, menggunakan identitas orang lain, atau melakukan penipuan dengan mengatasnamakan ENM Property.</p>
<h2>5. Batasan Tanggung Jawab</h2>
<p>Batasan tanggung jawab ENM Property diatur dalam halaman <a href="/disclaimer">Disclaimer</a> yang merupakan bagian tidak terpisahkan dari Agreement ini.</p>
<h2>6. Hak Kami</h2>
<p>ENM Property berhak menolak, membatalkan, atau menghentikan pemesanan atau akun apabila ada pelanggaran terhadap ketentuan ini, indikasi penipuan, atau alasan keamanan, sesuai ketentuan hukum yang berlaku.</p>
<h2>7. Hak Kekayaan Intelektual</h2>
<p>Seluruh konten website (logo, teks, foto, desain) adalah milik ENM Property atau pemilik hak yang sah, dan tidak boleh disalin atau digunakan tanpa izin tertulis.</p>
<h2>8. Perubahan Ketentuan</h2>
<p>Kami dapat memperbarui Agreement ini sewaktu-waktu. Versi terbaru berlaku sejak dipublikasikan di halaman ini. Penggunaan layanan setelah perubahan berarti Anda menyetujui versi terbaru.</p>
<h2>9. Hukum yang Berlaku dan Penyelesaian Sengketa</h2>
<p>Agreement ini diatur oleh hukum Republik Indonesia. Sengketa diselesaikan terlebih dahulu secara musyawarah. Jika tidak tercapai kesepakatan, sengketa diselesaikan melalui pengadilan yang berwenang di [KOTA/KABUPATEN, mis. Denpasar].</p>
<h2>10. Kontak</h2>
<p>ENM Property<br>Email: [EMAIL KONTAK]<br>WhatsApp: [NOMOR WHATSAPP]<br>Alamat: [ALAMAT]</p>`,
		ContentEN: `<p>Welcome to enmproperty.com ("ENM Property", "we"). By accessing, registering for, or using our website and services, you ("User" or "Renter") confirm that you have read, understood, and agreed to all the terms below. If you do not agree, please stop using this website.</p>
<h2>1. The Role of ENM Property</h2>
<p>ENM Property is an intermediary that connects Renters with villa/property owners or managers. We display property information, help with the booking process, and act as a communication channel. Properties are owned, managed, and operated by their respective owners or managers, not by ENM Property.</p>
<h2>2. Booking and Payment</h2>
<ul>
<li>A booking is valid once confirmed by ENM Property and/or the property owner.</li>
<li>Payment is made only through the official account in the name of ENM Property or the party we announce on our website/official contacts.</li>
<li>Prices, availability, and facilities may change at any time before a booking is confirmed.</li>
<li>Cancellation, rescheduling, and refund policies follow the terms provided at the time of booking.</li>
</ul>
<h2>3. Renter Obligations</h2>
<p>The Renter is required to:</p>
<ul>
<li>Provide accurate, complete, and reachable information.</li>
<li>Use the property in accordance with its intended use, capacity, and applicable house rules.</li>
<li>Maintain order, cleanliness, and safety of the property and respect the surrounding environment.</li>
<li>Look after personal belongings during the stay.</li>
<li>Compensate for damage to or loss of property facilities caused by the Renter, their guests, or parties they bring.</li>
<li>Not use the property for any unlawful activity.</li>
</ul>
<h2>4. Prohibited Conduct</h2>
<p>Users are prohibited from misusing the website, attempting to breach the system, spreading false or misleading content, using the identity of another person, or committing fraud in the name of ENM Property.</p>
<h2>5. Limitation of Liability</h2>
<p>The limitation of liability of ENM Property is set out on the <a href="/en/disclaimer">Disclaimer</a> page, which forms an inseparable part of this Agreement.</p>
<h2>6. Our Rights</h2>
<p>ENM Property reserves the right to refuse, cancel, or terminate a booking or account in the event of a breach of these terms, indications of fraud, or security reasons, in accordance with applicable law.</p>
<h2>7. Intellectual Property</h2>
<p>All website content (logo, text, photos, design) belongs to ENM Property or its rightful owners and may not be copied or used without written permission.</p>
<h2>8. Changes to the Terms</h2>
<p>We may update this Agreement at any time. The latest version applies from the moment it is published on this page. Continued use of the service after a change means you accept the latest version.</p>
<h2>9. Governing Law and Dispute Resolution</h2>
<p>This Agreement is governed by the laws of the Republic of Indonesia. Disputes are first resolved through deliberation. If no agreement is reached, disputes are resolved through the competent court in [CITY/REGENCY, e.g. Denpasar].</p>
<h2>10. Contact</h2>
<p>ENM Property<br>Email: [CONTACT EMAIL]<br>WhatsApp: [WHATSAPP NUMBER]<br>Address: [ADDRESS]</p>`,
	},
	{
		Slug:    models.LegalSlugDisclaimer,
		Title:   "Disclaimer",
		TitleEN: "Disclaimer",
		Content: `<p>Dengan menggunakan layanan ENM Property, Anda memahami dan menyetujui hal-hal berikut.</p>
<h2>1. Kedudukan ENM Property sebagai Perantara</h2>
<p>ENM Property hanya berperan sebagai perantara antara Penyewa dan pemilik/pengelola properti. Kami tidak memiliki, mengelola, atau mengawasi kegiatan sehari-hari di properti yang disewakan.</p>
<h2>2. Kecelakaan dan Cedera</h2>
<p>Aktivitas di dalam dan sekitar properti (termasuk area kolam renang, tangga, teras, taman, dan area lain) dilakukan atas risiko Penyewa sendiri. Sejauh diizinkan oleh hukum, ENM Property tidak bertanggung jawab atas kecelakaan, cedera, atau kerugian fisik yang dialami Penyewa atau tamunya, misalnya terpeleset, terjatuh, atau tenggelam, selama berada di properti yang disewa melalui ENM Property. Kami menyarankan Penyewa selalu berhati-hati, mengawasi anak-anak, dan mengikuti peraturan keselamatan di properti.</p>
<h2>3. Kehilangan, Pencurian, dan Kerusakan Barang</h2>
<p>Sejauh diizinkan oleh hukum, ENM Property tidak bertanggung jawab atas kehilangan, pencurian, atau kerusakan properti/barang yang dilakukan oleh Penyewa, tamu Penyewa, atau pihak ketiga lain, baik barang milik pemilik properti maupun barang milik Penyewa. Tanggung jawab atas kerugian tersebut berada pada pihak yang menyebabkannya. Penyewa wajib menjaga barang pribadinya dan sebaiknya tidak meninggalkan barang berharga tanpa pengawasan.</p>
<h2>4. Akurasi Informasi</h2>
<p>Kami berusaha menampilkan informasi (foto, fasilitas, harga, ketersediaan) seakurat mungkin, namun kondisi dapat berbeda dari yang ditampilkan karena informasi berasal dari pemilik/pengelola properti. ENM Property tidak menjamin informasi bebas dari kesalahan atau selalu terbaru.</p>
<h2>5. Kejadian di Luar Kendali (Force Majeure)</h2>
<p>ENM Property tidak bertanggung jawab atas keterlambatan atau kegagalan layanan akibat kejadian di luar kendali yang wajar, seperti bencana alam, cuaca ekstrem, gangguan listrik/internet, kebijakan pemerintah, atau keadaan darurat lainnya.</p>
<h2>6. Tautan Pihak Ketiga</h2>
<p>Website kami dapat memuat tautan ke website atau layanan pihak ketiga. Kami tidak bertanggung jawab atas isi maupun kebijakan pihak ketiga tersebut.</p>
<h2>7. Batas Berlakunya Disclaimer</h2>
<p>Disclaimer ini berlaku sejauh diizinkan oleh peraturan perundang-undangan di Indonesia. Disclaimer ini tidak menghapus hak Anda yang dilindungi oleh hukum, termasuk hak konsumen dan tanggung jawab kami atas kesalahan atau kelalaian yang menurut hukum memang menjadi tanggung jawab kami.</p>
<h2>8. Kontak</h2>
<p>Pertanyaan terkait Disclaimer: [EMAIL KONTAK] / [NOMOR WHATSAPP].</p>`,
		ContentEN: `<p>By using the services of ENM Property, you understand and agree to the following.</p>
<h2>1. ENM Property as an Intermediary</h2>
<p>ENM Property acts only as an intermediary between the Renter and the property owner/manager. We do not own, manage, or supervise the day-to-day operations of the rented property.</p>
<h2>2. Accidents and Injuries</h2>
<p>Activities in and around the property (including the pool area, stairs, terrace, garden, and other areas) are undertaken at the risk of the Renter. To the extent permitted by law, ENM Property is not liable for accidents, injuries, or physical harm experienced by the Renter or their guests, such as slipping, falling, or drowning, while at a property rented through ENM Property. We advise the Renter to always be careful, supervise children, and follow the safety rules at the property.</p>
<h2>3. Loss, Theft, and Damage to Property</h2>
<p>To the extent permitted by law, ENM Property is not liable for the loss, theft, or damage of property/belongings caused by the Renter, the guests of the Renter, or other third parties, whether the belongings belong to the property owner or the Renter. Responsibility for such losses lies with the party that caused them. The Renter must look after personal belongings and should not leave valuables unattended.</p>
<h2>4. Accuracy of Information</h2>
<p>We aim to display information (photos, facilities, prices, availability) as accurately as possible, but conditions may differ from what is shown because the information comes from the property owner/manager. ENM Property does not guarantee that the information is free from errors or always up to date.</p>
<h2>5. Events Beyond Our Control (Force Majeure)</h2>
<p>ENM Property is not liable for delays or service failures caused by events beyond reasonable control, such as natural disasters, extreme weather, electricity/internet disruptions, government policy, or other emergencies.</p>
<h2>6. Third-Party Links</h2>
<p>Our website may contain links to third-party websites or services. We are not responsible for the content or policies of those third parties.</p>
<h2>7. Scope of This Disclaimer</h2>
<p>This Disclaimer applies to the extent permitted by the laws and regulations of Indonesia. This Disclaimer does not remove your rights protected by law, including consumer rights and our responsibility for mistakes or negligence that the law places on us.</p>
<h2>8. Contact</h2>
<p>Questions about this Disclaimer: [CONTACT EMAIL] / [WHATSAPP NUMBER].</p>`,
	},
	{
		Slug:    models.LegalSlugPrivacyPolicy,
		Title:   "Privacy Policy (Kebijakan Privasi)",
		TitleEN: "Privacy Policy",
		Content: `<p>ENM Property menghargai privasi Anda. Kebijakan ini menjelaskan data apa yang kami kumpulkan, untuk apa digunakan, dan bagaimana kami menjaganya, dengan mengacu pada Undang-Undang Pelindungan Data Pribadi (UU No. 27 Tahun 2022) dan peraturan terkait.</p>
<h2>1. Data yang Kami Kumpulkan</h2>
<ul>
<li><strong>Data yang Anda berikan:</strong> nama, alamat email (saat sign up/berlangganan), nomor telepon/WhatsApp, dan data pemesanan.</li>
<li><strong>Data otomatis:</strong> alamat IP, jenis perangkat dan browser, halaman yang dikunjungi, serta data cookies untuk menjalankan dan meningkatkan website.</li>
</ul>
<h2>2. Tujuan Penggunaan Data</h2>
<ul>
<li>Memproses pemesanan dan menghubungi Anda terkait layanan.</li>
<li>Mengirim informasi, konfirmasi, dan (jika Anda setuju) promo atau pembaruan.</li>
<li>Meningkatkan kualitas website dan layanan.</li>
<li>Mencegah penipuan dan memenuhi kewajiban hukum.</li>
</ul>
<h2>3. Pembagian Data</h2>
<p>Kami tidak menjual data pribadi Anda. Data hanya dibagikan seperlunya kepada:</p>
<ul>
<li>Pemilik/pengelola properti yang Anda pesan, untuk keperluan pemesanan.</li>
<li>Penyedia layanan teknis (misalnya hosting, email, atau pembayaran) yang membantu operasional kami.</li>
<li>Pihak berwenang jika diwajibkan oleh hukum.</li>
</ul>
<h2>4. Keamanan Data</h2>
<p>Kami menerapkan langkah keamanan yang wajar untuk melindungi data Anda, antara lain pembatasan akses, penggunaan koneksi aman (HTTPS), dan pemantauan sistem. Namun tidak ada sistem internet yang 100% aman. Jika terjadi gangguan atau kebocoran data, kami akan menindaklanjuti dan memberi tahu pengguna yang terdampak sesuai ketentuan hukum yang berlaku.</p>
<h2>5. Gangguan Sistem dan Pihak Ketiga</h2>
<p>Jika terjadi gangguan atau error pada website yang menyebabkan data (misalnya email) diakses oleh pihak ketiga yang tidak berwenang, lalu digunakan untuk penipuan (scam), ENM Property tidak bertanggung jawab atas kerugian yang timbul dari tindakan pihak ketiga tersebut, sejauh diizinkan oleh hukum dan sepanjang kami telah menerapkan upaya pengamanan yang wajar. Kami akan tetap membantu menindaklanjuti dan menginformasikan langkah yang perlu Anda ambil.</p>
<h2>6. Waspada Penipuan</h2>
<p>ENM Property tidak pernah meminta password, kode OTP, atau PIN Anda, dan tidak meminta pembayaran ke rekening pribadi di luar yang tercantum di website/kontak resmi kami. Jika Anda menerima pesan mencurigakan yang mengatasnamakan ENM Property, jangan klik tautan atau transfer dana, dan segera hubungi kami di [EMAIL KONTAK] / [NOMOR WHATSAPP].</p>
<h2>7. Hak Anda</h2>
<p>Anda berhak mengakses, memperbaiki, menghapus, atau menarik persetujuan atas data pribadi Anda, serta berhenti berlangganan email promosi kapan saja. Ajukan permintaan melalui [EMAIL KONTAK].</p>
<h2>8. Penyimpanan Data</h2>
<p>Data disimpan selama diperlukan untuk tujuan di atas atau sesuai kewajiban hukum, lalu dihapus atau dianonimkan.</p>
<h2>9. Cookies</h2>
<p>Website menggunakan cookies untuk fungsi dasar dan analisis. Anda dapat mengatur atau menonaktifkan cookies melalui pengaturan browser, namun sebagian fitur mungkin tidak berfungsi optimal.</p>
<h2>10. Anak di Bawah Umur</h2>
<p>Layanan kami ditujukan untuk pengguna dewasa. Kami tidak dengan sengaja mengumpulkan data anak tanpa persetujuan orang tua/wali.</p>
<h2>11. Perubahan Kebijakan</h2>
<p>Kebijakan ini dapat diperbarui sewaktu-waktu. Versi terbaru berlaku sejak dipublikasikan di halaman ini.</p>
<h2>12. Kontak</h2>
<p>Pertanyaan atau permintaan terkait data pribadi:<br>Email: [EMAIL KONTAK]<br>WhatsApp: [NOMOR WHATSAPP]<br>Alamat: [ALAMAT]</p>`,
		ContentEN: `<p>ENM Property values your privacy. This policy explains what data we collect, what we use it for, and how we protect it, with reference to the Indonesian Personal Data Protection Law (Law No. 27 of 2022) and related regulations.</p>
<h2>1. Data We Collect</h2>
<ul>
<li><strong>Data you provide:</strong> name, email address (when signing up/subscribing), phone/WhatsApp number, and booking data.</li>
<li><strong>Automatic data:</strong> IP address, device and browser type, pages visited, and cookie data to run and improve the website.</li>
</ul>
<h2>2. Purpose of Data Use</h2>
<ul>
<li>To process bookings and contact you about the service.</li>
<li>To send information, confirmations, and (if you agree) promotions or updates.</li>
<li>To improve the quality of the website and services.</li>
<li>To prevent fraud and comply with legal obligations.</li>
</ul>
<h2>3. Data Sharing</h2>
<p>We do not sell your personal data. Data is shared only as necessary with:</p>
<ul>
<li>The owner/manager of the property you book, for booking purposes.</li>
<li>Technical service providers (for example hosting, email, or payment) that support our operations.</li>
<li>Authorities where required by law.</li>
</ul>
<h2>4. Data Security</h2>
<p>We apply reasonable security measures to protect your data, including access restrictions, the use of secure connections (HTTPS), and system monitoring. However, no internet system is 100% secure. If a disruption or data breach occurs, we will follow up and notify affected users in accordance with applicable law.</p>
<h2>5. System Disruptions and Third Parties</h2>
<p>If a disruption or error on the website causes data (for example email) to be accessed by unauthorized third parties and then used for fraud (scam), ENM Property is not liable for losses arising from the actions of those third parties, to the extent permitted by law and provided we have applied reasonable security measures. We will still help follow up and inform you of the steps you need to take.</p>
<h2>6. Beware of Fraud</h2>
<p>ENM Property never asks for your password, OTP code, or PIN, and never asks for payment to a personal account outside those listed on our website/official contacts. If you receive a suspicious message claiming to be from ENM Property, do not click links or transfer funds, and contact us immediately at [CONTACT EMAIL] / [WHATSAPP NUMBER].</p>
<h2>7. Your Rights</h2>
<p>You have the right to access, correct, delete, or withdraw consent for your personal data, and to unsubscribe from promotional emails at any time. Submit requests via [CONTACT EMAIL].</p>
<h2>8. Data Retention</h2>
<p>Data is stored for as long as needed for the purposes above or as required by law, then deleted or anonymized.</p>
<h2>9. Cookies</h2>
<p>The website uses cookies for basic functions and analytics. You can set or disable cookies through your browser settings, but some features may not work optimally.</p>
<h2>10. Minors</h2>
<p>Our services are intended for adult users. We do not knowingly collect data from children without the consent of a parent/guardian.</p>
<h2>11. Changes to This Policy</h2>
<p>This policy may be updated at any time. The latest version applies from the moment it is published on this page.</p>
<h2>12. Contact</h2>
<p>Questions or requests regarding personal data:<br>Email: [CONTACT EMAIL]<br>WhatsApp: [WHATSAPP NUMBER]<br>Address: [ADDRESS]</p>`,
	},
}

// SeedLegalPages mengisi halaman legal dengan isi bawaan bila slug-nya belum
// ada. Aman dipanggil berulang (idempoten) dan dipanggil untuk kedua driver
// data sehingga mode in-memory memiliki isi yang sama dengan PostgreSQL.
func SeedLegalPages(repos Repositories) error {
	now := time.Now()
	for _, item := range legalSeeds {
		if _, err := repos.LegalPages.GetBySlug(item.Slug); err == nil {
			continue
		} else if !IsNotFound(err) {
			return err
		}

		page := &models.LegalPage{
			Slug:                 item.Slug,
			Title:                item.Title,
			ContentHTML:          item.Content,
			DefaultContentHTML:   item.Content,
			TitleEN:              item.TitleEN,
			ContentHTMLEN:        item.ContentEN,
			DefaultContentHTMLEN: item.ContentEN,
			UpdatedBy:            "system",
			UpdatedAt:            now,
		}
		if err := repos.LegalPages.Create(page); err != nil {
			return err
		}
	}
	return nil
}
