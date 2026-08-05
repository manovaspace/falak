import type { StaffAvatar } from "./types";

export type DemoPersona = {
  id: string;
  role: "manager" | "staff";
  name: string; // English display
};

export const DEMO_PERSONAS: DemoPersona[] = [
  { id: "mgr-alireza", role: "manager", name: "Alireza Jafartash (Manager)" },
  { id: "staff-sara", role: "staff", name: "Sara Ahmadi" },
  { id: "staff-reza", role: "staff", name: "Reza Karimi" },
  { id: "staff-neda", role: "staff", name: "Neda Hosseini" },
  { id: "staff-amir", role: "staff", name: "Amir Mohammadi" },
  { id: "staff-maryam", role: "staff", name: "Maryam Rahimi" },
  { id: "staff-hossein", role: "staff", name: "Hossein Nazari" },
  { id: "staff-leila", role: "staff", name: "Leila Farahani" },
  { id: "staff-pouya", role: "staff", name: "Pouya Rostami" },
];

export const STAFF_AVATARS: StaffAvatar[] = [
  {
    id: "alireza",
    name: "Alireza",
    role: "manager",
    title: "Manager",
  },
  {
    id: "reza",
    name: "Reza",
    role: "chef",
    title: "Kitchen Chef",
  },
  {
    id: "sara",
    name: "Sara",
    role: "bar_lead",
    title: "Bar Lead",
  },
];

export function findPersona(id: string): DemoPersona | undefined {
  return DEMO_PERSONAS.find((p) => p.id === id);
}

export function findStaffAvatar(id: string): StaffAvatar | undefined {
  return STAFF_AVATARS.find((s) => s.id === id);
}

