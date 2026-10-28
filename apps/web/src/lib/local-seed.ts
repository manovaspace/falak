import type { LocalStore, Message, User } from "./store";

// Bump when the seed changes so browsers drop their stored copy.
export const LOCAL_SEED_VERSION = 3;

// People are not API-backed yet; this is the local team list the Team screen
// edits. Inventory, receipts and sign-in all come from the API.
const users: User[] = [
  {
    id: "u0",
    name: { fa: "توسعه‌دهنده سیستم", en: "System Developer" },
    phone: "09120000000",
    role: "developer",
    active: true,
  },
  {
    id: "u1",
    name: { fa: "سارا احمدی", en: "Sara Ahmadi" },
    phone: "09120000001",
    role: "admin",
    active: true,
  },
  {
    id: "u3",
    name: { fa: "مهدی کریمی", en: "Mehdi Karimi" },
    phone: "09120000003",
    role: "supervisor",
    active: true,
  },
  {
    id: "u2",
    name: { fa: "علی رضایی", en: "Ali Rezaei" },
    phone: "09120000002",
    role: "staff",
    active: true,
  },
  {
    id: "u4",
    name: { fa: "ندا حسینی", en: "Neda Hosseini" },
    phone: "09120000004",
    role: "staff",
    active: true,
  },
  {
    id: "u5",
    name: { fa: "رضا مرادی", en: "Reza Moradi" },
    phone: "09120000005",
    role: "staff",
    active: false,
  },
];

const ago = (now: Date, minutes: number) =>
  new Date(now.getTime() - minutes * 60_000).toISOString();

export function createLocalSeed(now: Date = new Date()): LocalStore {
  const messages: Message[] = [
    {
      id: "local-msg-1",
      userId: "u2",
      title: { fa: "یادآوری شیفت", en: "Shift reminder" },
      body: {
        fa: "قبل از شروع سرویس، انتقال مواد از فریزر و سردخانه به خط آشپزخانه را ثبت کنید.",
        en: "Before service starts, record the freezer and cold-room transfers to the kitchen line.",
      },
      createdAt: ago(now, 60 * 20),
      read: false,
    },
    {
      id: "local-msg-2",
      userId: "u4",
      title: { fa: "خوش آمدید", en: "Welcome" },
      body: {
        fa: "ورود، انتقال، مصرف و ضایعات را از صفحه‌ی اصلی ثبت کنید.",
        en: "Record receipts, transfers, usage, and waste from the home page.",
      },
      createdAt: ago(now, 60 * 24 * 10),
      read: true,
    },
  ];
  return { users, messages };
}
