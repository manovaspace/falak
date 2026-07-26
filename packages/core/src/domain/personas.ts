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

export function findPersona(id: string): DemoPersona | undefined {
  return DEMO_PERSONAS.find((p) => p.id === id);
}
