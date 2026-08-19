import type { StaffAvatar } from "./types";

export type DemoPersona = {
  id: string;
  role: "manager" | "staff";
  name: string;
  avatarId: string;
};

export const DEMO_PERSONAS: DemoPersona[] = [
  {
    id: "mgr-alireza",
    role: "manager",
    name: "علیرضا جعفری‌تاش",
    avatarId: "alireza",
  },
  { id: "staff-sara", role: "staff", name: "سارا احمدی", avatarId: "sara" },
  { id: "staff-reza", role: "staff", name: "رضا کریمی", avatarId: "reza" },
  { id: "staff-neda", role: "staff", name: "ندا حسینی", avatarId: "neda" },
  { id: "staff-amir", role: "staff", name: "امیر محمدی", avatarId: "amir" },
  {
    id: "staff-maryam",
    role: "staff",
    name: "مریم رحیمی",
    avatarId: "maryam",
  },
  {
    id: "staff-hossein",
    role: "staff",
    name: "حسین نظری",
    avatarId: "hossein",
  },
  {
    id: "staff-leila",
    role: "staff",
    name: "لیلا فراهانی",
    avatarId: "leila",
  },
  { id: "staff-pouya", role: "staff", name: "پویا رستمی", avatarId: "pouya" },
];

export const STAFF_AVATARS: StaffAvatar[] = [
  {
    id: "alireza",
    name: "علیرضا",
    role: "manager",
    title: "مدیر انبار",
    avatar_url: "/avatars/alireza.svg",
  },
  {
    id: "reza",
    name: "رضا",
    role: "chef",
    title: "سرآشپز",
    avatar_url: "/avatars/reza.svg",
  },
  {
    id: "sara",
    name: "سارا",
    role: "bar_lead",
    title: "مسئول بار",
    avatar_url: "/avatars/sara.svg",
  },
  {
    id: "neda",
    name: "ندا",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/neda.svg",
  },
  {
    id: "amir",
    name: "امیر",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/amir.svg",
  },
  {
    id: "maryam",
    name: "مریم",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/maryam.svg",
  },
  {
    id: "hossein",
    name: "حسین",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/hossein.svg",
  },
  {
    id: "leila",
    name: "لیلا",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/leila.svg",
  },
  {
    id: "pouya",
    name: "پویا",
    role: "staff",
    title: "کاربر انبار",
    avatar_url: "/avatars/pouya.svg",
  },
];

export function findPersona(id: string): DemoPersona | undefined {
  return DEMO_PERSONAS.find((p) => p.id === id);
}

export function findStaffAvatar(id: string): StaffAvatar | undefined {
  return STAFF_AVATARS.find((s) => s.id === id);
}

export function findPersonaAvatar(personaId: string): StaffAvatar | undefined {
  const persona = findPersona(personaId);
  return persona ? findStaffAvatar(persona.avatarId) : undefined;
}
