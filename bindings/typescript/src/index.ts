// JSONValue and isJSONValue are re-exported through ./generated, whose
// Generic.JSON wrappers use them; the namespaces below use the type.
import type { JSONValue } from './json-value';
import type { IdentityUUID } from './generated';
import { backend } from './backend';

/** Parse an Identity.UUID and return lowercase, hyphenated hex. */
export function parseIdentityUUIDToHyphenated(value: string): string {
  return backend.uuidToHyphenated(value);
}

/** Return compact base62 for 16 UUID bytes in network order. */
export function identityUUIDFromBytes(value: Uint8Array): IdentityUUID {
  return backend.uuidFromBytes(value) as IdentityUUID;
}

export * as validation from './validation';
export * from './generated';
export * from './pem';

export type Brand<T, TName extends string> = T & { readonly __brand: TName };

export namespace AgentSkill {
  export type Name = Brand<string, 'AgentSkill.Name'>;
}

export namespace Auth {
  export type JWT = Brand<string, 'Auth.JWT'>;
  export type OtpCode = Brand<string, 'Auth.OtpCode'>;
  export type Password = Brand<string, 'Auth.Password'>;
  export type TotpSecret = Brand<string, 'Auth.TotpSecret'>;
}

export namespace Contact {
  export type Email = Brand<string, 'Contact.Email'>;
  export type EmailMailbox = Brand<string, 'Contact.EmailMailbox'>;
  export type PhoneNumber = Brand<string, 'Contact.PhoneNumber'>;
}

export namespace Crypto {
  export type Base64 = Brand<string, 'Crypto.Base64'>;
  export type RSAPrivateKey = Brand<string, 'Crypto.RSAPrivateKey'>;
  export type RSAPublicKey = Brand<string, 'Crypto.RSAPublicKey'>;
  export type SHA256 = Brand<string, 'Crypto.SHA256'>;
}

export namespace Design {
  export type Color = Brand<string, 'Design.Color'>;
}

export namespace Embedding {
  export type Vector = Brand<readonly number[], 'Embedding.Vector'>;
}

export namespace File {
  export type MediaType = Brand<string, 'File.MediaType'>;
  export type Name = Brand<string, 'File.Name'>;
  export type RelativePath = Brand<string, 'File.RelativePath'>;
  export type SizeBytes = Brand<number, 'File.SizeBytes'>;
}

export namespace Finance {
  export type Currency = Brand<string, 'Finance.Currency'>;
  export type ExchangeRate = Brand<string, 'Finance.ExchangeRate'>;
  export type Money = Brand<number, 'Finance.Money'>;
  export type Percentage = Brand<string, 'Finance.Percentage'>;
  export type SignedMoney = Brand<number, 'Finance.SignedMoney'>;
  export type SignedPercentage = Brand<string, 'Finance.SignedPercentage'>;
}

export namespace Generic {
  export type Decimal = Brand<string, 'Generic.Decimal'>;
  export type Int64 = Brand<number, 'Generic.Int64'>;
  export type JSON = Brand<JSONValue, 'Generic.JSON'>;
  export type Probability = Brand<number, 'Generic.Probability'>;
  export type StringMap = Brand<Readonly<Record<string, string>>, 'Generic.StringMap'>;
}

export namespace Git {
  export type PathPattern = Brand<string, 'Git.PathPattern'>;
}

export namespace Geo {
  export type CountryCode = Brand<string, 'Geo.CountryCode'>;
  export type Location = Brand<{ readonly lat: number; readonly lon: number }, 'Geo.Location'>;
  export type PostalCode = Brand<string, 'Geo.PostalCode'>;
  export type SubdivisionCode = Brand<string, 'Geo.SubdivisionCode'>;
}

export namespace Identity {
  export type Name = Brand<string, 'Identity.Name'>;
  export type Slug = Brand<string, 'Identity.Slug'>;
  export type UUID = Brand<string, 'Identity.UUID'>;
  export type UserID = Brand<string, 'Identity.UserID'>;
}

export namespace Localization {
  export type Locale = Brand<string, 'Localization.Locale'>;
}

export namespace Network {
  export type DnsLabel = Brand<string, 'Network.DnsLabel'>;
  export type DomainName = Brand<string, 'Network.DomainName'>;
  export type Host = Brand<string, 'Network.Host'>;
  export type IpAddress = Brand<string, 'Network.IpAddress'>;
  export type Origin = Brand<string, 'Network.Origin'>;
  export type Port = Brand<number, 'Network.Port'>;
  export type Uri = Brand<string, 'Network.Uri'>;
  export type Url = Brand<string, 'Network.Url'>;
}

export namespace Ordering {
  export type Rank = Brand<number, 'Ordering.Rank'>;
}

export namespace Payment {
  export type CardCvv = Brand<string, 'Payment.CardCvv'>;
  export type CardLast4 = Brand<string, 'Payment.CardLast4'>;
  export type CardNetwork = Brand<string, 'Payment.CardNetwork'>;
  export type CardNumber = Brand<string, 'Payment.CardNumber'>;
}

export namespace Temporal {
  export type CronExpression = Brand<string, 'Temporal.CronExpression'>;
  export type Date = Brand<string, 'Temporal.Date'>;
  export type DateTime = Brand<string, 'Temporal.DateTime'>;
  export type DayOfMonth = Brand<number, 'Temporal.DayOfMonth'>;
  export type Days = Brand<number, 'Temporal.Days'>;
  export type Duration = Brand<string, 'Temporal.Duration'>;
  export type Hours = Brand<number, 'Temporal.Hours'>;
  export type LocalDateTime = Brand<string, 'Temporal.LocalDateTime'>;
  export type Milliseconds = Brand<number, 'Temporal.Milliseconds'>;
  export type Minutes = Brand<number, 'Temporal.Minutes'>;
  export type Month = Brand<string, 'Temporal.Month'>;
  export type MonthDay = Brand<string, 'Temporal.MonthDay'>;
  export type Months = Brand<number, 'Temporal.Months'>;
  export type Period = Brand<string, 'Temporal.Period'>;
  export type Quarter = Brand<string, 'Temporal.Quarter'>;
  export type QuarterYear = Brand<string, 'Temporal.QuarterYear'>;
  export type RecurrenceRule = Brand<string, 'Temporal.RecurrenceRule'>;
  export type Seconds = Brand<number, 'Temporal.Seconds'>;
  export type SignedPeriod = Brand<string, 'Temporal.SignedPeriod'>;
  export type Time = Brand<string, 'Temporal.Time'>;
  export type TimeZone = Brand<string, 'Temporal.TimeZone'>;
  export type Year = Brand<string, 'Temporal.Year'>;
  export type YearMonth = Brand<string, 'Temporal.YearMonth'>;
  export type Years = Brand<number, 'Temporal.Years'>;
}

export namespace Text {
  export type Markdown = Brand<string, 'Text.Markdown'>;
  export type Regex = Brand<string, 'Text.Regex'>;
  export type Sql = Brand<string, 'Text.Sql'>;
}

export namespace Version {
  export type SemVer = Brand<string, 'Version.SemVer'>;
}

export type { ScalarBackend } from './backend';
export { loadBackend, napiBackend, wasmBackend } from './backend';
