const pad = (n: number) => String(n).padStart(2, "0");

// dateInputValue is the value of a date input for an ISO time, on this device. null is empty.
export function dateInputValue(iso: string | null | undefined): string {
  if (!iso) return "";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "";
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

// dateTimeInputValue is the value of a datetime-local input for a time, on this device.
export function dateTimeInputValue(date: Date): string {
  return `${dateInputValue(date.toISOString())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}
