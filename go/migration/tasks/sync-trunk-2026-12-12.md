# Implementation Plan

Track — the upstream sync of 2026-12-12. Reading what Apache changed, saying
which [`JAVA-BUGS.md`](../JAVA-BUGS.md) entries it closed, and giving the Go the
ones it needs.

**Branch: `update/sync-trunk-2026-12-12`** — from and back to `migration-base`.

The merge is `51d857cf3`, "Merge origin/trunk into migration-base", with
`7bdc10cc1` (PDFBOX-6410) at the trunk end, 2026-12-12 05:43 JST. The third
sync. It brought **178 Apache commits** from 2026-11-21 to 2026-12-12 over
**197 files** and **nothing under `go/`**.

| Module | Files |
| --- | ---: |
| `pdfbox` | 115 |
| `fontbox` | 26 |
| `tools` | 16 |
| `io` | 13 |
| `pdfbox-layout-awt` | 7 |
| `xmpbox` | 5 |
| `examples` | 5 |
| `debugger` | 5 |
| `pdfbox-layout-fop` | 3 |
| `parent`, `README.md`, `.github` | 3 |

One conflict, in `README.md`: the heading, Apache's "Apache PDFBox" against this
fork's "pdfbox-go". The fork's heading stays, the body being the Go port's
either way. PDFBOX-5660 (`2e8474a0e`) also removed the CodeQL workflow and its
badge upstream, so `.github/workflows/codeql-analysis.yml` went with the merge
and the repository now has no workflow at all — which is what
[`AGENTS.md`](../../../AGENTS.md) already assumed, the Go gate being run by hand.

## What this sync did to the bug list

**Forty-two of the seventy-six entries are closed upstream.** That is more than the
two earlier syncs together: 2026-09-07 closed one (entry 38) and 2026-11-21
closed seventeen.

The pass ran the way the earlier ones did. Of the 76 entries, 65 name a Java
file this merge touched; of those, 40 had the very lines they quote changed; and
each of those 40 has an Apache commit whose subject is the defect the entry
describes.

| # | Apache | Issue | # | Apache | Issue |
| ---: | --- | --- | ---: | --- | --- |
| 1 | `12c792f81` | PDFBOX-6349 | 44 | `07ff82739` | PDFBOX-6321 |
| 2 | `a99998697` | PDFBOX-6373 | 45 | `b5d67412e` | PDFBOX-6321 |
| 3 | `bcebaa8d3` | PDFBOX-6374 | 46 | `e2fa53f33` | PDFBOX-6321 |
| 4 | `0c85e16b3` | PDFBOX-6321 | 47 | `bffe3172c` | PDFBOX-6321 |
| 11 | `2daf9b1be` | PDFBOX-6321 | 52 | `69b358c21` | PDFBOX-6321 |
| 13 | `d42b84001` | PDFBOX-6321 | 53 | `672b3701d` | PDFBOX-6378 |
| 14 | `5a40de71e` | PDFBOX-6321 | 54 | `509ca9e05` | PDFBOX-6321 |
| 15 | `fc31cbc95` | PDFBOX-6339 | 55 | `de96a618a` | PDFBOX-6321 |
| 19 | `83b642891` | PDFBOX-6321 | 60 | `0a63aa006` | PDFBOX-6321 |
| 21 | `f6fa6a794` | PDFBOX-6321 | 61 | `9663fc153` | PDFBOX-6321 |
| 25 | `f6ad7dd2d` | PDFBOX-6321 | 62 | `61b340846` | PDFBOX-6371 |
| 28 | `0bd3f90b3` | PDFBOX-6321 | 63 | `ae5f353fb` | PDFBOX-6321 |
| 30 | `17f3c2a0b` | PDFBOX-6321 | 68 | `1f3087ce7` | PDFBOX-6321 |
| 31 | `4a4830b7e` | PDFBOX-6359 | 71 | `f085c3c44` | PDFBOX-6321 |
| 33 | `bdb38ff89` | PDFBOX-6321 | 73 | `fd54bdb30` | PDFBOX-6321 |
| 34 | `ad2ce932c` | PDFBOX-6321 | 74 | `96763c138` | PDFBOX-6321 |
| 35 | `cd9b59894` | PDFBOX-6321 | 80 | `d1c3d968e` | PDFBOX-6321 |
| 36 | `0a5d1f640` | PDFBOX-6321 | 84 | `34a40df9b` | PDFBOX-6321 |
| 41 | `786ce9cd1` | PDFBOX-6321 | 86 | `2900f597d` | PDFBOX-6393 |
| 42 | `0de716285` | PDFBOX-6321 | 90 | `f4a6e1163` | PDFBOX-6321 |

**PDFBOX-6321 accounts for 31 of the 40**, and for 48 of the 178 commits. It is
not one change: it is a long run of small fixes, most of them marked "as
suggested by copilot" — a missing `& 0xFF`, a `-1` added to a byte count, an
off-by-one, an NPE, a dead branch, a leaked `FileChannel`. The same shapes
`JAVA-BUGS.md` groups by, found by a different reader.

## Confirmed entry by entry: 42 fixed, one not, one never a defect

The forty were found by machine first: the file changed, the line the entry
quotes went, and an Apache commit said it was that defect. Every one has since
been read out of the merged tree, hunk by hunk, and three answers changed.

- **Entry 52 is not fixed.** PDFBOX-6321 made the comparison null-safe ---
  `X_DEFAULT.equals(...)` rather than the other way round --- which handles an
  `xml:lang` whose *value* is null. But `reorganizeAltOrder` still writes
  `it.next().getAttribute(LANG_NAME).getValue()`, so an alternative carrying no
  `xml:lang` at all still raises NullPointerException. The entry carries a
  **Not resolved upstream** line now.
- **Entry 5 was never a defect.** `getBytes` returns
  `Arrays.copyOf(nameBytes, nameBytes.length)`, and has since Apache
  `e07c92389` (PDFBOX-6178, 2026-03-19), which predates this fork's snapshot of
  the Java. The entry was wrong when it was written, and the entry says so now.
- **Entries 43, 66 and 72 are fixed**, and the first pass missed them because
  the code around them was rewritten rather than edited: `89418302e` for
  `/Reasons` and `/LegalAttestation`, and `efa454ee0` --- PDFBOX-6372,
  "improve locking behavior" --- for the lock order and for `close()` walking
  the buffer list under `synchronized (buffers)`.

So of the 76 entries: **42 this sync fixed**, 3 the earlier syncs fixed, 1 was
never a defect, and 30 are still open in the Java.

## The Go side of the forty, read

Thirty of the forty `track/java-bug-fixes` had already fixed in the Go. Whether
Apache reached the same answer in each is still unread, and the entries say so.

The other ten are read, and two of them left work:

- **Entry 11** was marked `Kept in the Go` as unobservable, and that was wrong.
  Only the *length* of the leading whitespace was honoured, so the bytes a
  caller got back differed. `ParseHexString` indexes from the offset now, as
  Apache does.
- **Entry 90** the port did carry: `filterList` refused a `/Filter` array that
  held an indirect reference. It dereferences with `GetObject` now, and
  `PDStream.Filters` leaves out an entry that is not a name.

Those two are the only places the port needed changing for this sync. The other
forty needed none.

The remaining eight the port never carried, for the reasons the entries already
gave: Go has no `ready()` (13) and no reflection over constants (42); the port
stats the file before it opens anything (73), writes the TIFF directory itself
(80), and answers an absent qualifier or an empty date rather than dereferencing
it (52, 60). Two are the other way round --- **47 and 71 were deliberate
divergences of the port's, and Apache has now arrived at the same answer**: keep
the first close failure, and close everything.

So of the forty, the port needed two changes, both made on this branch, and the
thirty that `track/java-bug-fixes` fixed are what is left to read.

## What this branch has not done

**It has not re-read the Go against the thirty.** Each entry's **Resolved
upstream** line says what the Java now does and repeats what the entry already
recorded about the port, marked as not re-verified. Of the 40:

- most were fixed in the Go on `track/java-bug-fixes`, and whether Apache
  reached the same answer is unchecked — entry by entry, that is the work;
- some the Go kept deliberately, and for those the Java has now moved away from
  the port rather than towards it;
- a few no branch has judged, so the Go still carries them.

**It has not read the other 157 files**, nor the 138 commits that closed no
entry. `pdfbox-layout-awt` (7 files), `io` (13) and `tools` (16) are untouched
ground here, and the added tests upstream — `TestPDFParser` +370,
`Type1CharStringSeacTest` +323, `EncryptedDocumentTest` +315,
`CompositeGlyphLimitTest` +279 — are the kind this port ports rather than
writes.

**It has not touched `STATUS.md`**, which still describes the port as of the
previous sync.

## Rules — do not break these

- **NEVER change the Java.** The files this sync brought in are the new
  reference.
- **NEVER delete an entry from `JAVA-BUGS.md`** on an agent's judgement. An
  entry upstream has fixed gains a **Resolved upstream** line; the seventeen
  removed on 2026-11-21 went because the repository owner said to.
- **NEVER commit to `migration-base` directly.**
- The gate runs per commit: `go build ./...`, `gofmt -l .`, `go vet ./...`,
  `go test -count=1 ./...`, and `forcetypeassert` where `track/forcetypeassert`
  has reached.
