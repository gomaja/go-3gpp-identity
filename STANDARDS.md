# Standards and scope

Checked on **2026-12-24**. The 3GPP archive listings and portal version
records agreed. The public change-request lists showed no approved changes
targeting a later version. The text of TS 23.003 §§2.2, 2.3, 6.2.1–6.3, 12.1
and Annex B is unchanged from V20.1.0 to V20.2.0.

| Specification | Version | Uploaded | Sources |
| --- | --- | --- | --- |
| TS 23.003 | V20.2.0 (2026-12) | 2026-12-15 | [Archive](https://www.3gpp.org/ftp/Specs/archive/23_series/23.003/) · [Portal](https://portal.3gpp.org/desktopmodules/Specifications/SpecificationDetails.aspx?specificationId=729) · [CRs](https://portal.3gpp.org/ChangeRequests.aspx?q=1&specnumber=23.003) |
| TS 24.008 | V20.2.0 (2026-12) | 2026-12-18 | [Archive](https://www.3gpp.org/ftp/Specs/archive/24_series/24.008/) · [Portal](https://portal.3gpp.org/desktopmodules/Specifications/SpecificationDetails.aspx?specificationId=1015) · [CRs](https://portal.3gpp.org/ChangeRequests.aspx?q=1&specnumber=24.008) |
| TS 24.501 | V20.2.0 (2026-12) | 2026-12-19 | [Archive](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/) · [Portal](https://portal.3gpp.org/desktopmodules/Specifications/SpecificationDetails.aspx?specificationId=3370) · [CRs](https://portal.3gpp.org/ChangeRequests.aspx?q=1&specnumber=24.501) |
| TS 29.002 | V19.1.0 (2025-12) | 2026-01-07 | [Archive](https://www.3gpp.org/ftp/Specs/archive/29_series/29.002/) · [Portal](https://portal.3gpp.org/desktopmodules/Specifications/SpecificationDetails.aspx?specificationId=1585) · [CRs](https://portal.3gpp.org/ChangeRequests.aspx?q=1&specnumber=29.002) |

## IMSI

TS 23.003 §§2.2–2.3 and [ITU-T E.212 (06/2024)](https://www.itu.int/rec/T-REC-E.212/en)
§§3.2–3.5, 5 and 6.1 specify three decimal fields and a 15-digit maximum.
The MCC has three digits, the MNC has two or three, and the MSIN identifies
a subscription. E.212 §5(d) leaves the MSIN length to the assignee subject
to national policy. Neither document gives an explicit six-digit minimum.

This package requires a nonempty MSIN. A five-digit MCC/MNC prefix alone
cannot pass. With a configured two-digit MNC, the MSIN can have 1–10 digits.
With a three-digit MNC, it can have 1–9. `ValidateIMSI` checks the combined
range of 6–15 digits. `SplitIMSI` applies the configured MNC width (TS 23.003
§2.2 NOTE 1). MAP's 3–8 octet TBCD container (TS 29.002 §17.7.8) alone
cannot establish the number of digits or the presence of the MSIN.

TS 23.003 §3.3 assigns MSISDNs under [ITU-T E.164 (02/2026)](https://www.itu.int/rec/T-REC-E.164/en).
The international number length in E.164 §6.1 applies to telephone numbers.
MSISDNs and whole-identity TBCD coding are outside this module.

## IMEI and IMEISV

TS 23.003 §§6.2.1–6.2.2 define an eight-digit TAC and six-digit SNR. The
15th IMEI digit is a manual-entry check digit or a transmitted zero spare.
An IMEISV adds a two-digit SVN to the original 14 digits. TS 24.008 §10.5.1.4
also specifies the 15- and 16-digit forms. In MAP's eight-octet IMEI type
(TS 29.002 §17.7.8), the final octet carries zero and filler without SVN,
or both SVN digits with SVN. TS 23.003 §6.3 reserves SVN 99. The package
rejects it on send and permits receivers to retain it.

Annex B.1 excludes SVN from the checksum. Annex B.2 doubles D1, D3, …, D13
counting from the right, adds the decimal digits of the products and the
undoubled digits, then complements the sum to a multiple of ten. A sum
already divisible by ten gives zero. Annex B.3 gives `260531793113837`.

TS 23.003 Annex B.1 points to clause 3 for the check digit and cites
ISO/IEC 7812 as [3]. The IMEI definition is in §6.2.1. In §1.1.1, [3] is
TS 23.060 and [40] is the non-specific reference to ISO/IEC 7812.
The current numbering-system edition is [ISO/IEC 7812-1:2017](https://www.iso.org/standard/70484.html),
edition 5, confirmed in 2022. The implementation follows the explicit
algorithm in TS 23.003 Annex B.2.

## PLMN identity

TS 23.003 §12.1 defines the PLMN identifier as MCC followed by MNC.
TS 29.002 §17.7.8 defines its three-octet coding, reused in §17.7.13.
The same layout occurs in TS 24.008 §10.5.1.3 (LAI octets 2–4) and
TS 24.501 §§9.11.3.4 (5G-GUTI and IMSI-based SUCI octets 5–7) and
9.11.3.85 (PLMN identity IE octets 3–5).

| Value octet | Low nibble | High nibble |
| --- | --- | --- |
| 1 | MCC1 | MCC2 |
| 2 | MCC3 | MNC3 or `F` for two digits |
| 3 | MNC1 | MNC2 |

All other nibbles must be decimal. `000-000` is structurally representable.
The codec assigns no wildcard meaning to zeros or to `ff ff ff`, which
fails validation. Handling a deleted LAI under TS 24.008 §10.5.1.3 belongs
to the enclosing protocol. Assignment checks require network data. For
example, TS 23.003 §2.2 prohibits overlapping assignments such as `25` and
`025` under the same geographic MCC in a mixed plan. Each value has its
own distinct encoding.

## Source files

| Archive | Bytes | SHA-256 |
| --- | ---: | --- |
| [23003-k20.zip](https://www.3gpp.org/ftp/Specs/archive/23_series/23.003/23003-k20.zip) | 1126354 | `12a41c34beb1549028046d66cac21893fdf1bdedd33ca94fd60a3d22c831ef34` |
| [24008-k20.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.008/24008-k20.zip) | 4168909 | `10dcb2e9e6a1964c89065c7861e7130718021eea6273102ee8e7a6620bd264b4` |
| [24501-k20.zip](https://www.3gpp.org/ftp/Specs/archive/24_series/24.501/24501-k20.zip) | 4370426 | `ba9981feabfa58b16f9323166dea698aa8e6e3281ca1c4beebda125f412f40c6` |
| [29002-j10.zip](https://www.3gpp.org/ftp/Specs/archive/29_series/29.002/29002-j10.zip) | 6379182 | `ce8369c9fd6d8e8d5d2a226b89a0d059e02f72b7e8e85fd00b4328edaa262e64` |

Recheck archive listings, version records and change requests on each
significant revisit. Record the date and any disagreements here.
