import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "حریم خصوصی فلک",
  description:
    "سیاست حریم خصوصی فلک: اطلاعاتی که جمع‌آوری می‌کنیم، کوکی‌ها، داده‌های کاربر Google و حقوق شما.",
};

const GOOGLE_POLICY_URL =
  "https://developers.google.com/terms/api-services-user-data-policy";

const SECTION_HEADING =
  "text-base font-semibold tracking-tight text-foreground";
const BODY = "text-sm leading-7 text-foreground";
const LIST = "ps-5 list-disc space-y-2 text-sm leading-7 text-foreground";
const LINK =
  "font-medium text-primary underline underline-offset-2 focus-visible:outline-2 focus-visible:outline-primary";

/**
 * The Falak privacy policy in Persian, served at /privacy on every Falak host.
 * It is public and static: no sign-in, no tenant lookup, no API call.
 */
export default function PrivacyPage() {
  return (
    <main className="min-h-dvh bg-background px-4 py-10 text-start text-foreground sm:py-16">
      <article className="mx-auto w-full max-w-[70ch] space-y-8">
        <header className="space-y-2">
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            حریم خصوصی فلک
          </h1>
          <p className="text-sm text-muted-foreground">
            آخرین به‌روزرسانی: ۲ آذر ۱۴۰۵
          </p>
        </header>

        <p className={BODY}>
          <span className="font-semibold">بهره‌بردار:</span>{" "}
          <span dir="ltr">Manova</span> (
          <a href="https://manova.space" rel="noopener" className={LINK}>
            <span dir="ltr">manova.space</span>
          </a>
          ). <span className="font-semibold">تماس:</span> از طریق{" "}
          <a href="https://manova.space" rel="noopener" className={LINK}>
            <span dir="ltr">manova.space</span>
          </a>
          .
        </p>

        <section aria-labelledby="privacy-1" className="space-y-3">
          <h2 id="privacy-1" className={SECTION_HEADING}>
            ۱. فلک چیست
          </h2>
          <p className={BODY}>
            فلک یک سرویس فضای کاری است. سازمانی که از فلک استفاده می‌کند، به
            اعضای خود دسترسی به فضای کاری اختصاصی خود را می‌دهد، روی نشانی
            اختصاصی خودش به شکل{" "}
            <code dir="ltr" className="font-mono text-xs">
              &lt;workspace&gt;.falak.&lt;environment&gt;
            </code>
            .
          </p>
        </section>

        <section aria-labelledby="privacy-2" className="space-y-3">
          <h2 id="privacy-2" className={SECTION_HEADING}>
            ۲. اطلاعاتی که جمع‌آوری می‌کنیم
          </h2>
          <ul className={LIST}>
            <li>
              <span className="font-semibold">حساب کاربری:</span> نام کاربری،
              نشانی ایمیل و شماره موبایل، هر کدام که بدهید، و هش گذرواژه‌تان. خود
              گذرواژه را هرگز ذخیره نمی‌کنیم.
            </li>
            <li>
              <span className="font-semibold">ورود با Google:</span> شناسه حساب
              Google شما (مقدار{" "}
              <code dir="ltr" className="font-mono text-xs">
                sub
              </code>
              )، نشانی ایمیل، اینکه Google آن را تأییدشده گزارش می‌کند یا نه، و
              نام شما. ما فقط محدوده‌های دسترسی{" "}
              <code dir="ltr" className="font-mono text-xs">
                openid
              </code>
              ،{" "}
              <code dir="ltr" className="font-mono text-xs">
                email
              </code>{" "}
              و{" "}
              <code dir="ltr" className="font-mono text-xs">
                profile
              </code>{" "}
              را درخواست می‌کنیم. دسترسی به Gmail، Drive، Calendar یا Contacts را
              درخواست نمی‌کنیم و توکن‌های دسترسی و توکن‌های تازه‌سازی Google را نگه
              نمی‌داریم.
            </li>
            <li>
              <span className="font-semibold">دعوت‌ها:</span> نشانی ایمیل یا
              شماره موبایلی که سازمان به آن دعوت کرده، و یک کد یک‌بارمصرف که برای
              تأیید همان شماره یا نشانی فرستاده می‌شود.
            </li>
            <li>
              <span className="font-semibold">عضویت‌ها:</span> سازمان‌هایی که به
              آن‌ها تعلق دارید، نقش شما در هر کدام و وضعیت آن‌ها (فعال یا
              تعلیق‌شده).
            </li>
            <li>
              <span className="font-semibold">سوابق امنیتی:</span> توکن‌های نشست
              هش‌شده، زمان هر ورود، و نشانی شبکه‌ای که برای محدود کردن تلاش‌های
              ورود تکراری به کار می‌رود. سابقهٔ ممیزی تغییرات حساب‌ها و عضویت‌ها را
              ثبت می‌کند.
            </li>
            <li>
              <span className="font-semibold">محتوای فضای کاری:</span> آنچه اعضا
              در یک فضای کاری وارد می‌کنند، متعلق به همان سازمان است.
            </li>
          </ul>
        </section>

        <section aria-labelledby="privacy-3" className="space-y-3">
          <h2 id="privacy-3" className={SECTION_HEADING}>
            ۳. کوکی‌ها
          </h2>
          <p className={BODY}>
            فلک فقط کوکی‌هایی را به کار می‌برد که برای ورود شما لازم است:
          </p>
          <div className="overflow-x-auto rounded-lg border border-border">
            <Table>
              <TableHeader>
                <TableRow className="border-b border-border bg-muted">
                  <TableHead className="whitespace-normal px-3 py-2 text-xs font-semibold text-muted-foreground">
                    کوکی
                  </TableHead>
                  <TableHead className="whitespace-normal px-3 py-2 text-xs font-semibold text-muted-foreground">
                    کاربرد
                  </TableHead>
                  <TableHead className="whitespace-normal px-3 py-2 text-xs font-semibold text-muted-foreground">
                    مدت اعتبار
                  </TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow className="border-b border-border">
                  <TableCell className="px-3 py-2 align-top text-sm">
                    <code dir="ltr" className="font-mono text-xs">
                      falak_refresh
                    </code>
                  </TableCell>
                  <TableCell className="whitespace-normal px-3 py-2 align-top text-sm leading-6">
                    نگه داشتن ورود شما به یک فضای کاری؛ فقط برای نشانی همان فضای
                    کاری تنظیم می‌شود
                  </TableCell>
                  <TableCell className="whitespace-normal px-3 py-2 align-top text-sm leading-6">
                    تا زمان خروج شما یا انقضای آن
                  </TableCell>
                </TableRow>
                <TableRow>
                  <TableCell className="px-3 py-2 align-top text-sm">
                    <code dir="ltr" className="font-mono text-xs">
                      falak_sso
                    </code>
                  </TableCell>
                  <TableCell className="whitespace-normal px-3 py-2 align-top text-sm leading-6">
                    محافظت از ورود با Google در برابر جعل، وقتی در سرویس Google
                    هستید
                  </TableCell>
                  <TableCell className="whitespace-normal px-3 py-2 align-top text-sm leading-6">
                    ۱۰ دقیقه
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
          <p className={BODY}>فلک هیچ کوکی تبلیغاتی یا تحلیلی تنظیم نمی‌کند.</p>
        </section>

        <section aria-labelledby="privacy-4" className="space-y-3">
          <h2 id="privacy-4" className={SECTION_HEADING}>
            ۴. داده‌های کاربر Google
          </h2>
          <p className={BODY}>
            استفادهٔ فلک از اطلاعاتی که از API های Google دریافت می‌شود، با{" "}
            <a href={GOOGLE_POLICY_URL} rel="noopener" className={LINK}>
              <span dir="ltr">Google API Services User Data Policy</span>
            </a>{" "}
            مطابقت دارد، از جمله الزامات «استفادهٔ محدود».
          </p>
          <p className={BODY}>
            ما داده‌های ورود با Google را فقط برای ورود شما و برای ساختن یا وصل
            کردن حساب فلک‌تان به کار می‌بریم. این داده‌ها را نمی‌فروشیم، برای
            تبلیغات به کار نمی‌بریم، و جز برای امن نگه داشتن سرویس، پایبندی به
            قانون یا با رضایت شما، به کسی اجازهٔ خواندن آن‌ها را نمی‌دهیم.
          </p>
        </section>

        <section aria-labelledby="privacy-5" className="space-y-3">
          <h2 id="privacy-5" className={SECTION_HEADING}>
            ۵. چگونه از اطلاعات استفاده می‌کنیم
          </h2>
          <ul className={LIST}>
            <li>برای ورود شما و نمایش فضاهای کاری‌ای که به آن‌ها تعلق دارید؛</li>
            <li>برای ارسال دعوت‌ها و تأیید نشانی یا شمارهٔ دریافت‌کننده؛</li>
            <li>
              برای امن نگه داشتن حساب‌ها، از جمله محدود کردن تلاش‌های ورود تکراری؛
            </li>
            <li>برای اداره، پشتیبانی و رفع اشکال سرویس.</li>
          </ul>
        </section>

        <section aria-labelledby="privacy-6" className="space-y-3">
          <h2 id="privacy-6" className={SECTION_HEADING}>
            ۶. با چه کسانی به اشتراک می‌گذاریم
          </h2>
          <p className={BODY}>
            فقط با ارائه‌دهندگانی که فلک را برای ما اجرا می‌کنند: میزبان سرورهای
            ما، Vercel (میزبانی وب)، Cloudflare (DNS)، Google (ورود) و
            ارائه‌دهندهٔ ارسال پیام‌های دعوت. ما اطلاعات شخصی را نمی‌فروشیم.
          </p>
        </section>

        <section aria-labelledby="privacy-7" className="space-y-3">
          <h2 id="privacy-7" className={SECTION_HEADING}>
            ۷. نگهداری اطلاعات تا کی است
          </h2>
          <ul className={LIST}>
            <li>
              حساب‌ها تا زمانی نگه داشته می‌شوند که فعال باشند. می‌توانید از ما
              بخواهید حساب شما را حذف کنیم.
            </li>
            <li>
              کدهای یک‌بارمصرف و تلاش‌های ورود با Google فقط تا انقضای آن‌ها، که
              چند دقیقه است، نگه داشته می‌شوند.
            </li>
            <li>توکن‌های نشست با خروج شما یا با انقضای آن‌ها پایان می‌یابند.</li>
          </ul>
        </section>

        <section aria-labelledby="privacy-8" className="space-y-3">
          <h2 id="privacy-8" className={SECTION_HEADING}>
            ۸. انتخاب‌های شما
          </h2>
          <p className={BODY}>
            می‌توانید از هر فضای کاری خارج شوید، Google را از روش‌های ورودتان حذف
            کنید، و از طریق راه تماس بالا بخواهید به حساب‌تان دسترسی داده شود، آن
            را اصلاح یا حذف کنیم.
          </p>
        </section>

        <section aria-labelledby="privacy-9" className="space-y-3">
          <h2 id="privacy-9" className={SECTION_HEADING}>
            ۹. محیط نمایشی
          </h2>
          <p className={BODY}>
            نمایش فلک در{" "}
            <code dir="ltr" className="font-mono text-xs">
              demo.manova.space
            </code>{" "}
            برای آزمایش است. داده‌های آن ممکن است هر زمان بازنشانی شود. از
            اطلاعات شخصی واقعی در آن استفاده نکنید.
          </p>
        </section>

        <section aria-labelledby="privacy-10" className="space-y-3">
          <h2 id="privacy-10" className={SECTION_HEADING}>
            ۱۰. تغییرات
          </h2>
          <p className={BODY}>
            وقتی فلک روش مدیریت اطلاعات را تغییر دهد، این صفحه و تاریخ آن را
            به‌روز می‌کنیم.
          </p>
        </section>
      </article>
    </main>
  );
}
