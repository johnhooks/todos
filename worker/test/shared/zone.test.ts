import { describe, expect, it } from "vitest";
import { nextDay } from "../../src/shared/domain/time";
import { Zone } from "../../src/shared/domain/zone";
import type { Timestamp } from "../../src/shared/types";

const at = (s: string) => s as Timestamp;
const hours = (a: string, b: string) => (Date.parse(b) - Date.parse(a)) / 3_600_000;

describe("Zone", () => {
  it("is the identity in UTC", () => {
    const utc = new Zone("UTC");
    expect(utc.startOfDay("2026-10-14")).toBe("2026-10-14T00:00:00Z");
    expect(utc.today(at("2026-10-14T23:59:59Z"))).toBe("2026-10-14");
  });

  it("starts a day at local midnight in Chicago, in daylight time and out of it", () => {
    const chicago = new Zone("America/Chicago");
    expect(chicago.startOfDay("2026-10-14")).toBe("2026-10-14T05:00:00Z");
    expect(chicago.startOfDay("2026-12-01")).toBe("2026-12-01T06:00:00Z");
    expect(chicago.today(at("2026-10-15T03:00:00Z"))).toBe("2026-10-14");
    expect(chicago.today(at("2026-10-15T05:00:00Z"))).toBe("2026-10-15");
  });

  it("has a 23-hour day when daylight time starts and a 25-hour day when it ends", () => {
    const chicago = new Zone("America/Chicago");
    expect(chicago.startOfDay("2026-03-08")).toBe("2026-03-08T06:00:00Z");
    expect(chicago.startOfDay("2026-03-09")).toBe("2026-03-09T05:00:00Z");
    expect(hours(chicago.startOfDay("2026-03-08"), chicago.startOfDay("2026-03-09"))).toBe(23);
    expect(chicago.startOfDay("2026-11-01")).toBe("2026-11-01T05:00:00Z");
    expect(hours(chicago.startOfDay("2026-11-01"), chicago.startOfDay("2026-11-02"))).toBe(25);
  });

  it("starts a day the evening before in UTC east of it", () => {
    expect(new Zone("Asia/Tokyo").startOfDay("2026-10-14")).toBe("2026-10-13T15:00:00Z");
    expect(new Zone("Asia/Kolkata").startOfDay("2026-10-14")).toBe("2026-10-13T18:30:00Z");
    expect(new Zone("Asia/Tokyo").today(at("2026-10-13T15:00:00Z"))).toBe("2026-10-14");
  });

  it.each([
    ["America/Santiago", "2026-09-06", "2026-09-06T04:00:00Z", 23],
    ["America/Havana", "2026-11-01", "2026-11-01T04:00:00Z", 25],
    ["Pacific/Apia", "2011-12-30", "2011-12-30T10:00:00Z", 0],
  ])("resolves missing or repeated midnight in %s", (name, date, start, duration) => {
    const zone = new Zone(name);
    expect(zone.startOfDay(date)).toBe(start);
    expect(hours(zone.startOfDay(date), zone.startOfDay(nextDay(date)))).toBe(duration);
    expect(zone.today(at(new Date(Date.parse(start) - 1000).toISOString())) < date).toBe(true);
    expect(zone.today(at(start)) >= date).toBe(true);
  });

  it("refuses a name the runtime does not know", () => {
    expect(() => new Zone("Mars/Olympus_Mons")).toThrow(RangeError);
  });

  it("finds the next day in the first century and after the last day", () => {
    expect(nextDay("0050-02-28")).toBe("0050-03-01");
    expect(nextDay("9999-12-31")).toBe("10000-01-01");
    expect(new Zone("UTC").startOfDay("0050-03-01")).toBe("0050-03-01T00:00:00Z");
    expect(new Zone("UTC").startOfDay("10000-01-01")).toBe("9999-12-31T24:00:00Z");
  });

  it("finds the next day across months and years", () => {
    expect(nextDay("2026-02-28")).toBe("2026-03-01");
    expect(nextDay("2028-02-28")).toBe("2028-02-29");
    expect(nextDay("2026-12-31")).toBe("2027-01-01");
  });
});
