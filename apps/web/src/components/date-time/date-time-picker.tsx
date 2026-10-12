"use client";

import { Input, Label } from "@manovaspace/ui";
import { useId } from "react";

function zonedParts(value: string, timeZone: string) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(new Date(value));
  return Object.fromEntries(parts.map((part) => [part.type, part.value]));
}

function fromZonedParts(date: string, time: string, timeZone: string): string {
  const [year, month, day] = date.split("-").map(Number);
  const [hour, minute] = time.split(":").map(Number);
  const wallTime = Date.UTC(
    year ?? 0,
    (month ?? 1) - 1,
    day ?? 1,
    hour ?? 0,
    minute ?? 0,
  );
  let instant = wallTime;
  // Resolve the offset using the requested zone rather than the browser zone.
  for (let attempt = 0; attempt < 3; attempt += 1) {
    const parts = zonedParts(new Date(instant).toISOString(), timeZone);
    const zonedAsUTC = Date.UTC(
      Number(parts.year),
      Number(parts.month) - 1,
      Number(parts.day),
      Number(parts.hour),
      Number(parts.minute),
    );
    instant += wallTime - zonedAsUTC;
  }
  return new Date(instant).toISOString();
}

export function DateTimePicker({
  value,
  onValueChange,
  timeZone = "Asia/Tehran",
  dateLabel,
  timeLabel,
}: {
  value: string;
  onValueChange: (value: string) => void;
  timeZone?: string;
  dateLabel: string;
  timeLabel: string;
}) {
  const id = useId();
  const parts = value ? zonedParts(value, timeZone) : {};
  const date = parts.year ? `${parts.year}-${parts.month}-${parts.day}` : "";
  const time = parts.hour ? `${parts.hour}:${parts.minute}` : "";

  function update(nextDate: string, nextTime: string) {
    if (nextDate && nextTime)
      onValueChange(fromZonedParts(nextDate, nextTime, timeZone));
  }

  return (
    <div className="grid grid-cols-2 gap-2">
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-date`}>{dateLabel}</Label>
        <Input
          id={`${id}-date`}
          type="date"
          value={date}
          onChange={(event) => update(event.target.value, time || "00:00")}
        />
      </div>
      <div className="grid gap-1.5">
        <Label htmlFor={`${id}-time`}>{timeLabel}</Label>
        <Input
          id={`${id}-time`}
          type="time"
          value={time}
          onChange={(event) => update(date, event.target.value)}
        />
      </div>
    </div>
  );
}
