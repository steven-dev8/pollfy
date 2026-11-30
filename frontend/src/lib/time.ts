import { Temporal } from "@js-temporal/polyfill";
import { i18n, tr } from "./i18n";
import type { Option } from "./api";
export const DEFAULT_ZONE = "America/Sao_Paulo";
export const zones = [
  { id: DEFAULT_ZONE, name: "São Paulo" },
  { id: "America/Manaus", name: "Manaus" },
  { id: "America/Rio_Branco", name: "Rio Branco" },
  { id: "America/Noronha", name: "Fernando de Noronha" },
  { id: "America/New_York", name: "Nova York" },
  { id: "America/Los_Angeles", name: "Los Angeles" },
  { id: "Europe/Lisbon", name: "Lisboa" },
  { id: "Europe/London", name: "Londres" },
  { id: "Europe/Paris", name: "Paris" },
  { id: "Asia/Tokyo", name: "Tóquio" },
  { id: "UTC", name: "UTC" },
];
export const zoneLabel = (zone = DEFAULT_ZONE) =>
  tr(zones.find((z) => z.id === zone)?.name || zone);
export function toInstant(
  date: string,
  time: string,
  zone = DEFAULT_ZONE,
): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !/^\d{2}:\d{2}(:\d{2})?$/.test(time))
    throw new Error("Invalid date");
  return Temporal.PlainDateTime.from(`${date}T${time}`, { overflow: "reject" })
    .toZonedDateTime(zone, { disambiguation: "reject" })
    .toInstant()
    .toString();
}
export function dateLabel(value: string, zone = DEFAULT_ZONE) {
  return new Intl.DateTimeFormat(i18n.global.locale.value, {
    timeZone: zone,
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).format(new Date(value));
}
export function optionLabel(option: Option, zone = DEFAULT_ZONE) {
  if (option.text !== undefined) return option.text;
  const locale = i18n.global.locale.value;
  const start = Temporal.Instant.from(option.starts_at!).toZonedDateTimeISO(
    zone,
  );
  const end = option.ends_at
    ? Temporal.Instant.from(option.ends_at).toZonedDateTimeISO(zone)
    : null;
  const date = (value: Temporal.ZonedDateTime) =>
    new Intl.DateTimeFormat(locale, {
      timeZone: zone,
      day: "2-digit",
      month: "2-digit",
      ...(end && end.year !== start.year ? { year: "numeric" as const } : {}),
    }).format(new Date(Number(value.epochMilliseconds)));
  const time = (value: Temporal.ZonedDateTime) =>
    locale === "pt-BR"
      ? `${value.hour}h${value.minute ? String(value.minute).padStart(2, "0") : ""}`
      : new Intl.DateTimeFormat(locale, {
          timeZone: zone,
          hour: "2-digit",
          minute: "2-digit",
          hourCycle: "h23",
        }).format(new Date(Number(value.epochMilliseconds)));
  return `${date(start)}, ${time(start)}${end ? `–${start.toPlainDate().equals(end.toPlainDate()) ? "" : date(end) + ", "}${time(end)}` : ""}`;
}
