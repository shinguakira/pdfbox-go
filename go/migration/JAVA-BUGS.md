# Java bugs found while porting

Defects and surprising behaviour noticed in the Java source during the port. The file exists so that a reader who later finds the Go behaving oddly can see whether the Java does the same thing, on purpose — and, where the two now differ, why.

## The entries

Where each one stands on both sides, as `fixed`, `partial` or `not`. Entry 51 alone reads `closed` on both sides: it was judged not to be a bug, so there is nothing to fix. **Upstream** carries Apache's commit and issue where it is fixed; **Go** the commits from [`track/java-bug-fixes`](tasks/track-java-bug-fixes.md).

| # | Upstream | Go | Entry |
| ---: | --- | --- | --- |
| 1 | fixed `12c792f81` PDFBOX-6349 | fixed `2d30b2fe9` `4333f60dc` | `COSInteger.equals` truncates to 32 bits |
| 2 | fixed `a99998697` PDFBOX-6373 | not | [`RandomAccessReadBuffer.read` adds a `-1` sentinel to its byte count](#2-randomaccessreadbufferread-adds-a--1-sentinel-to-its-byte-count) |
| 3 | fixed `bcebaa8d3` PDFBOX-6374 | fixed `7431552b6` `9bb8c4573` | `SequenceRandomAccessRead.read` has the same `-1` accumulation |
| 4 | fixed `0c85e16b3` PDFBOX-6321 | fixed `5ff84720f` | `TestCOSBase.testByteArrays` never checks the lengths |
| 5 | fixed `e07c92389` PDFBOX-6178 | fixed `a43e4ef64` | [`COSName.getBytes` hands out its internal array](#5-cosnamegetbytes-hands-out-its-internal-array) |
| 6 | not | not | [A null key is kept in the cross-reference table](#6-a-null-key-is-kept-in-the-cross-reference-table) |
| 7 | not | not | [The evicted page buffer is reused while a cursor may still hold it](#7-the-evicted-page-buffer-is-reused-while-a-cursor-may-still-hold-it) |
| 8 | not | fixed `985fcd51c` `72c82bdce` | [`COSName` parsing drops the `#` on a premature end of input](#8-cosname-parsing-drops-the--on-a-premature-end-of-input) |
| 9 | not | fixed `809ad9e22` | [A malformed inline image leaves `inlineImageDepth` stuck at 1](#9-a-malformed-inline-image-leaves-inlineimagedepth-stuck-at-1) |
| 10 | fixed `fe86341c0` PDFBOX-6351 | fixed `7f7becb68` | A truncated inline image loses its last two bytes |
| 11 | fixed `2daf9b1be` PDFBOX-6321 | fixed `12e3578ec` | [`COSString.parseHex` computes a whitespace offset and never uses it](#11-cosstringparsehex-computes-a-whitespace-offset-and-never-uses-it) |
| 13 | fixed `d42b84001` PDFBOX-6321 | not | [`GlyphList.loadList` stops at the first stream that is not ready](#13-glyphlistloadlist-stops-at-the-first-stream-that-is-not-ready) |
| 14 | fixed `5a40de71e` PDFBOX-6321 | fixed `b81338462` `212ce8508` | `PDFontDescriptor.getPanose` dereferences a missing `/Panose` entry |
| 15 | fixed `fc31cbc95` PDFBOX-6339 | fixed `2a9070e45` `cae9c1247` | `PDFTextStripper.handleDirection` reverses UTF-16 units, breaking any character outside the basic plane |
| 19 | fixed `83b642891` PDFBOX-6321 | fixed `b47d5bbf9` `d41feeec9` | `FileSystemFontProvider.writeFontInfo` sign-extends a Panose byte before hex |
| 21 | fixed `f6fa6a794` PDFBOX-6321 | fixed `875a26c90` `ae17e61a6` | `FileSystemFontProvider.createFSIgnored` builds an entry with a null parent |
| 22 | fixed `7d88f6910` PDFBOX-6380 | not | [`KerningTable.read` can never take its version 1 branch](#22-kerningtableread-can-never-take-its-version-1-branch) |
| 25 | fixed `f6ad7dd2d` PDFBOX-6321 | fixed `0434768ef` | `PDEncryption.getRecipientsLength` dereferences a missing /Recipients |
| 26 | fixed `10e7f2d30` PDFBOX-6321 | fixed `98674c3b1` `272b326e2` | `SecurityHandlerFactory.registerHandler` does not refuse a duplicate policy |
| 28 | fixed `0bd3f90b3` PDFBOX-6321 | fixed `f5ca5e2ef` | `LZWFilter.findPatternCode` returns a negative code for a high byte |
| 30 | fixed `17f3c2a0b` PDFBOX-6321 | fixed `b67121988` `4c89d5f62` | `ASCIIHexFilter` adds -1 for a digit that is not hexadecimal |
| 31 | fixed `4a4830b7e` PDFBOX-6359 | fixed `21c950cfa` `5018105d6` | `SampledImageReader.from8bit` writes a region to the wrong rows |
| 33 | fixed `bdb38ff89` PDFBOX-6321 | fixed `80f16e003` `e5bc417c2` `237463062` | `ToUnicodeWriter.allowDestinationRange` checks only one of its two strings |
| 34 | fixed `ad2ce932c` PDFBOX-6321 | fixed `386db40a5` `5302ef308` | `PageExtractor.extract` throws where its own javadoc promises a blank document |
| 35 | fixed `cd9b59894` PDFBOX-6321 | fixed `af905188e` `c597b54b5` `52b1b2143` | `COSName.BEAD` is `"BEAD"`, and the specification says `/Bead` |
| 36 | fixed `0a5d1f640` PDFBOX-6321 | fixed `10f54c0a9` | `PDWindowsLaunchParams.setOperation` writes the wrong key |
| 38 | fixed `d404dd774` PDFBOX-5660 | fixed `adcd0d011` | `PDUserAttributeObject` reads `/P` without checking it is there |
| 39 | fixed `e35b841ec` PDFBOX-6321 | fixed `b9f5a68c2` | `PDStructureNode.insertBefore` inserts at -1 when the reference kid is not found |
| 41 | fixed `786ce9cd1` PDFBOX-6321 | fixed `5d1bb7a43` | `PDFourColours` pads a short array to five entries |
| 42 | fixed `0de716285` PDFBOX-6321 | not | [`StandardStructureTypes.types` collects itself](#42-standardstructuretypestypes-collects-itself) |
| 43 | fixed `89418302e` PDFBOX-6321 | fixed `c5cdf023e` `6ddd81efb` | `PDSeedValue` writes strings into `/Reasons` and `/LegalAttestation` and reads them back as names |
| 44 | fixed `07ff82739` PDFBOX-6321 | fixed `a03d11715` `732665e92` | `FDFAnnotationFreeText.getRotation` reads a string that `setRotation` wrote as an integer |
| 45 | fixed `b5d67412e` PDFBOX-6321 | fixed `5f17be6fb` | `FDFDictionary.getPages` reads the array with `get` rather than `getObject` |
| 46 | fixed `e2fa53f33` PDFBOX-6321 | fixed `1b2b1e1bc` | `PDStreamTest` builds its stop filters from `COSName.toString()` |
| 47 | fixed `bffe3172c` PDFBOX-6321 | not | [`SignatureOptions.close` loses the first of two close failures](#47-signatureoptionsclose-loses-the-first-of-two-close-failures) |
| 48 | not | not | [`PDDocumentCatalog.getAcroForm()` changes the document it is asked to read](#48-pddocumentcataloggetacroform-changes-the-document-it-is-asked-to-read) |
| 49 | fixed `b4fa2456d` PDFBOX-6321 | fixed `fc1dd054a` | `PageDrawer.drawTilingPattern` restores nothing when the pattern stream fails |
| 50 | fixed `4575810bc` PDFBOX-6321 | fixed `e9d935eb2` | `PageDrawer.showAnnotation` leaves the page rotated when an annotation fails |
| 51 | closed | closed | [`PDColorSpace.create` drops the resources when it builds a pattern's underlying colour space](#51-pdcolorspacecreate-drops-the-resources-when-it-builds-a-patterns-underlying-colour-space) |
| 52 | fixed `e6071ae77` PDFBOX-6321 | not | [`XMPSchema.reorganizeAltOrder` dereferences a missing `xml:lang`](#52-xmpschemareorganizealtorder-dereferences-a-missing-xmllang) |
| 53 | fixed `672b3701d` PDFBOX-6378 | fixed `871e3f1a1` | `XMPSchema.merge` stops at the first value both schemas already have |
| 54 | fixed `509ca9e05` PDFBOX-6321 | fixed `e140bf495` | `TiffSchema.setArtist` stores a type its own getter cannot see |
| 55 | fixed `de96a618a` PDFBOX-6321 | fixed `456752d4a` | `XMPMediaManagementSchema.addVersions` writes the wrong kind of array |
| 57 | fixed `6609e9856` PDFBOX-6321 | not | [`DomXmpParser.parseDescriptionInner` reaches through a null type](#57-domxmpparserparsedescriptioninner-reaches-through-a-null-type) |
| 58 | fixed `0b491ff3b` PDFBOX-6379 | not | [`XMPMetadata.createAndAddPDFAExtensionSchemaWithNS` ignores its argument](#58-xmpmetadatacreateandaddpdfaextensionschemawithns-ignores-its-argument) |
| 59 | not | not | [`XmpSerializer` cannot write a property whose element had no prefix](#59-xmpserializer-cannot-write-a-property-whose-element-had-no-prefix) |
| 60 | fixed `0a63aa006` PDFBOX-6321 | not | [`XMPSchema.removeUnqualifiedSequenceDateValue` dereferences an empty date](#60-xmpschemaremoveunqualifiedsequencedatevalue-dereferences-an-empty-date) |
| 61 | fixed `9663fc153` PDFBOX-6321 | fixed `1218696b0` `a15df80e0` | `XMPSchema.getUnqualifiedSequenceDateValueList` puts nulls in the list |
| 62 | fixed `61b340846` PDFBOX-6371 | fixed `21e0b2ef7` | `ScratchFile.markPagesAsFree` walks to `count` rather than `off + count` |
| 63 | fixed `ae5f353fb` PDFBOX-6321 | fixed `77df96a13` | `PDPage.getContentsForStreamParsing` skips the predictor |
| 64 | fixed `ee936434a` PDFBOX-6387 | not | [`MemoryUsageSetting.setupMixed`'s javadoc names two equivalences, and neither holds](#64-memoryusagesettingsetupmixeds-javadoc-names-two-equivalences-and-neither-holds) |
| 65 | fixed `a70cf8d9c` PDFBOX-6321 | not | [`RandomAccessReadMemoryMappedFile.createView` checks nothing and reaches through the released buffer](#65-randomaccessreadmemorymappedfilecreateview-checks-nothing-and-reaches-through-the-released-buffer) |
| 66 | fixed `efa454ee0` PDFBOX-6372 | fixed `e6c61a64d` | `ScratchFile` takes its two locks in both orders, and deadlocks |
| 67 | fixed `486f6bb85` PDFBOX-6321 | fixed `28fb68e44` `8a16257cb` | `RandomAccessReadView.rewind` checks nothing, and reads outside the view |
| 68 | fixed `1f3087ce7` PDFBOX-6321 | fixed `2b0a0860b` | The default `available()` has no lower bound, and answers a negative count |
| 69 | fixed `ffe276a18` PDFBOX-6389 | fixed `6d3d5f3bd` | A write at an exact chunk boundary lands on the first byte of the chunk |
| 70 | not | not | [`SequenceRandomAccessRead` checks the list it was given, not the list it keeps](#70-sequencerandomaccessread-checks-the-list-it-was-given-not-the-list-it-keeps) |
| 71 | fixed `f085c3c44` PDFBOX-6321 | not | [`SequenceRandomAccessRead.close` leaks every source after the first failure](#71-sequencerandomaccessreadclose-leaks-every-source-after-the-first-failure) |
| 72 | fixed `efa454ee0` PDFBOX-6372 | fixed `4e7f0d705` | `ScratchFile.close` walks the buffer list without the lock the list has |
| 73 | fixed `fd54bdb30` PDFBOX-6321 | not | [`RandomAccessReadMemoryMappedFile` leaks its channel on a file it refuses](#73-randomaccessreadmemorymappedfile-leaks-its-channel-on-a-file-it-refuses) |
| 74 | fixed `96763c138` PDFBOX-6321 | fixed `863322826` `d1c78c469` `10aca79ac` | `TrueTypeEmbedder.getTag` indexes its alphabet with a negative remainder |
| 75 | fixed `b2e9c2f66` PDFBOX-6321 | fixed `14e19e1af` `1d62badf4` | `ExportXFDF` reports "this PDF does not contain a form" and exits 0 |
| 76 | fixed `12eead10a` PDFBOX-6321 | fixed `973f6227f` `1d62badf4` | `ImportXFDF` raises NullPointerException on a document with no form |
| 77 | fixed `c4ea34d55` PDFBOX-4951 | fixed `0497b3925` | `GlyphLayoutProcessorAwt.checkMissingGlyphs` prints half a surrogate pair |
| 78 | not | not | [`GlyphLayoutDIN91379.pdf` was rendered from a string the test no longer has](#78-glyphlayoutdin91379pdf-was-rendered-from-a-string-the-test-no-longer-has) |
| 79 | fixed `936f6c6b1` PDFBOX-6375 | fixed `7ceea7e31` `b697fa6c8` | `Encrypt` adds one recipient object N times, so only the last `-certFile` survives |
| 80 | fixed `d1c3d968e` PDFBOX-6321 | not | [`TIFFUtil.updateMetadata` looks for the IFD in a node it has just built](#80-tiffutilupdatemetadata-looks-for-the-ifd-in-a-node-it-has-just-built) |
| 81 | not | not | [The BMP resolution `TestImageIOUtils` asserts is written only by a test-scope dependency](#81-the-bmp-resolution-testimageioutils-asserts-is-written-only-by-a-test-scope-dependency) |
| 84 | fixed `34a40df9b` PDFBOX-6321 | fixed `6563340e8` `745e719e4` | `PDFMergerUtility` never merges the page mode, because the branch that would cannot run |
| 85 | not | fixed `f5d6a8f0b` `9e18e6906` | [`TilingPaint.ceiling` is a floor, and its javadoc says otherwise](#85-tilingpaintceiling-is-a-floor-and-its-javadoc-says-otherwise) |
| 86 | fixed `2900f597d` PDFBOX-6393 | fixed `0c1ddabf3` `3ac27e167` | `TilingPaintFactory`'s cache cannot hit for an uncoloured pattern, and would throw if it did |
| 89 | fixed `497956604` PDFBOX-6321 | not | [`PublicKeySecurityHandler` copies a 256-bit key out of a 160-bit digest for an encryption version it does not implement](#89-publickeysecurityhandler-copies-a-256-bit-key-out-of-a-160-bit-digest-for-an-encryption-version-it-does-not-implement) |
| 90 | fixed `f4a6e1163` PDFBOX-6321 | fixed `9fa1c2fa4` `bcae8af3e` | [`PDStream.getFilters` hands back an unresolved reference as a `COSName`](#90-pdstreamgetfilters-hands-back-an-unresolved-reference-as-a-cosname) |
| 91 | not | not | [A type 4 function with too few outputs takes the whole page down, not the shading](#91-a-type-4-function-with-too-few-outputs-takes-the-whole-page-down-not-the-shading) |
| 92 | fixed `47d20cb71` PDFBOX-6331 | fixed `f99e5f982` | Type 4 `roll` pops past the bottom of the stack when `\|j\|` exceeds `n` |
| 93 | fixed `47d20cb71` `78b2bdb16` PDFBOX-6331 | fixed `807fe8863` `34e57022e` | [Type 4 comparisons compare two integers as `float`](#93-type-4-comparisons-compare-two-integers-as-float) |
| 94 | fixed `eddffeada` PDFBOX-6321 | not | [`XMPSchema.setUnqualifiedLanguagePropertyValue` dereferences a missing `xml:lang`](#94-xmpschemasetunqualifiedlanguagepropertyvalue-dereferences-a-missing-xmllang) |

## How to add an entry

**Keep the numbering stable.** Do not renumber, compact or reorder: the task files, the commit messages and the comments in the Go all cite an entry by its number.

**Seventeen numbers are missing**: 12, 16, 17, 18, 20, 23, 24, 27, 29, 32, 37, 40, 56, 82, 83, 87 and 88. Apache fixed all seventeen, the sync of 2026-11-21 brought the fixes in, and the entries were removed from this file on 2026-11-21 on the repository owner's instruction. The numbers are **not reused**: the Go still cites every one of them, in a comment at the site or in the name of a test file. What each one was, with the Apache commit and the issue, is in the commit that removed them and in [`tasks/update-sync-original-update.md`](tasks/update-sync-original-update.md).

## How they group

### By what it takes to reproduce one

The question anyone judging an entry asks first. Every number it carries appears exactly once, but it does not yet carry all of them: **89 and 90 are not placed**, and were not when they were written.

| | Group | Entries | | What reproducing one takes |
| --- | --- | --- | ---: | --- |
| A | parser and filters | 6, 8, 9, 10, 14, 30, 63, 92, 93 | 9 | **one malformed PDF.** A name ending `/A#2` at end of input, a truncated inline image, an ASCII85 stream carrying `0xFF`, a non-hex digit in an ASCIIHex stream, a predictor on a content stream, a TIFF predictor with no columns |
| B | rendering and text extraction | 15, 31, 49, 50, 51, 85, 86, 91 | 8 | a PDF, but **opening it is not enough** — it has to be rasterized, or the text pulled out |
| C | fonts | 13, 19, 21, 74 | 4 | **a font file, not a PDF.** A CID-keyed CFF with a sheared FontMatrix in both DICTs, a `uniXXXX` name with no cmap, a scan of the system fonts |
| D | XMP | 57 | 1 | a malformed XMP packet, which a PDF can carry |
| E | writing, merging, round trip | 33, 35, 43, 44, 45, 48, 79 | 7 | **write it and read it back.** `/Type /BEAD`, `/Reasons` written as strings and read as names, a merge that mixes the destination into itself |
| F | the Java API alone | 1, 5, 25, 26, 34, 38, 39, 41, 52, 53, 54, 55, 58, 59, 60, 61, 64, 94 | 18 | **no PDF reaches these.** The caller has to hold the object and call the method |
| G | the io layer | 2, 7, 47, 62, 65, 66, 67, 68, 69, 70, 71, 72, 73 | 13 | timing, or the life of the process: a lock order, a leaked handle, a swallowed close failure, a read count that is one too many |
| H | unreachable code | 3, 11, 22, 28, 36, 42, 80, 84 | 8 | **nothing reproduces these.** The defect is that a branch cannot be taken: `/Suspects` cannot be set to true, `KerningTable`'s version 1 arm cannot run, the merge's page-mode branch cannot run |
| I | a Java test | 4, 46, 78, 81 | 4 | nothing. The library is right and the test is not |
| J | tools and diagnostics | 75, 76, 77 | 3 | run the command |

### By the shape of the mistake

Not a partition: an entry can be two shapes at once, and 28 is.

| Shape | Entries | |
| --- | --- | ---: |
| a setter and its getter disagree on the type, so nothing round-trips | 43, 44, 54, 55 | 4 |
| the `-1` a read returns is added to a count | 2, 3, 30 | 3 |
| fields saved and restored without a `finally`, so a throw leaves the wreckage | 47, 49, 50, 71, 73 | 5 |
| a null that is never checked | 14, 25, 38, 52, 57, 60, 65, 76, 94 | 9 |
| bits and integers: a truncation to 32, a sign extension, a floor called a ceiling, two integers compared in `float` | 1, 19, 28, 74, 85, 93 | 6 |
| a branch that cannot be taken | 22, 28, 36, 42, 80, 84, 86 | 7 |

---

## 2. `RandomAccessReadBuffer.read` adds a `-1` sentinel to its byte count

**Where** `io/src/main/java/org/apache/pdfbox/io/RandomAccessReadBuffer.java`, `read(byte[], int, int)`

```java
while (bytesRead < length && available() > 0)
{
    if (currentBufferPointer == chunkSize) { nextBuffer(); }
    bytesRead += readRemainingBytes(b, offset + bytesRead, length - bytesRead);
}
```

**What it does** `readRemainingBytes` returns `-1` when the chunk has nothing left. That `-1` is added to the running total, so a read that ends this way reports one byte fewer than it produced. the returned count is wrong, and a caller looping on it reads the same byte twice. The loop condition bounds the damage to one byte per read.

**What correct would be** stop when `readRemainingBytes` returns a non-positive value.

**In the Go** kept. `go/pdfio/readbuffer.go`, `ReadBuffer.Read`. Unobservable. `readFromChunk` answers -1 in exactly two cases -- the cursor is past the end, or the chunk is spent -- and the loop that would add it checks `remaining() > 0` and moves to the next chunk before every call, so neither can happen there. A `ReadBuffer` owns its own bytes, so nothing can tell it there are more than it has; entry 3 is the same arithmetic and **is** reachable, because a view can. See `TestSequenceReadCannotAccumulateMinusOne` in `go/pdfio/javabugfixes_test.go` for the case that stays correct here.

---

## 5. `COSName.getBytes` hands out its internal array

**Where** `pdfbox/src/main/java/org/apache/pdfbox/cos/COSName.java`, `getBytes`

**What it does** returns `nameBytes` directly. Names are interned in a shared map, so a caller that writes to the returned array corrupts that name for every holder of it, process-wide. the corruption is silent and global. No caller in PDFBox writes to it today, which is why it has never bitten.

**What correct would be** return a copy, or document the array as read-only.

**In the Go** fixed. `go/pdfbox/cos/name.go`, `Name.Bytes`. `Name.Bytes` answers a copy. Names are interned, so the array Java hands out is shared by every holder of that name and a caller who writes through it renames all of them. Nothing in either tree does, and `Bytes` has no caller inside the port, so the copy costs nothing. Tested by `TestNameBytesIsACopy` in `go/pdfbox/cos/javabugfixes_test.go`.

**Not a defect — this entry is wrong.** `getBytes` returns `Arrays.copyOf(nameBytes, nameBytes.length)`, and has since Apache `e07c92389` (PDFBOX-6178, PDFBOX-4076, 2026-03-19), which predates this fork's snapshot of the Java. So no state of the Java this repository has ever held hands out the internal array, and there was nothing for the port to carry: `Name.Bytes` answering a copy matches the Java rather than diverging from it. Found while confirming the 2026-12-12 sync entry by entry. See [`tasks/sync-trunk-2026-12-12.md`](tasks/sync-trunk-2026-12-12.md).

---

## 6. A null key is kept in the cross-reference table

**Where** `pdfbox/src/main/java/org/apache/pdfbox/cos/COSDocument.java`, `addXRefTable`, and `XrefTrailerResolver.setXRef`

**What it does** a `null` `COSObjectKey` goes into the map and every reader is expected to check for it. PDFBOX-6132 is the bug report from a reader that did not. it is a null-check obligation spread across every consumer of the table, and it has already been missed once.

**What correct would be** reject the key where it enters, since a key that cannot be looked up or resolved carries no information.

**In the Go** kept. `go/pdfbox/cos/document.go`, `AddXRefTable`, which keeps a nil key in a separate field so `XRefTable` still returns it. "Correct" is a judgement. A parser that drops what it cannot key may lose an object that could still be recovered, and one that keeps it may key on null. There is no correct to fix *to*, only a choice between two behaviours, and that choice belongs to whoever is reading damaged files.

**Upstream** not fixed. The sync of 2026-11-21 rewrote this table and left the null in it: PDFBOX-6268 (`c11132642`, 2026-09-21) replaced the `HashMap` field with an `XrefTable` subclass that indexes its keys so the stored instance can be found, and `addXRefTable` is still `xrefTable.putAll(xrefTableValues)` with nothing asked of the keys. The entry's open question — whether keeping a null key is deliberate — is not answered, but the table has now been rewritten once with the null still allowed.

---

## 7. The evicted page buffer is reused while a cursor may still hold it

**Where** `io/src/main/java/org/apache/pdfbox/io/RandomAccessReadBufferedFile.java`

```java
protected boolean removeEldestEntry(Map.Entry<Long, ByteBuffer> eldest) {
    final boolean doRemove = size() > MAX_CACHED_PAGES;
    if (doRemove) {
        lastRemovedCachePage = eldest.getValue();
        lastRemovedCachePage.clear();
    }
    return doRemove;
}
```

`readPage` then reuses `lastRemovedCachePage` for the next page read.

**What it does** an evicted page's buffer is refilled with different data. If anything still references it as its current page, that reference now reads the wrong bytes. it would produce silently wrong bytes rather than an error, which is the worst failure mode for a parser.

**What correct would be** allocate a fresh buffer, or make sure no cursor can hold an evicted page.

**In the Go** not carried. `go/pdfio/bufferedfile.go` does not reuse evicted buffers; Go's garbage collector makes the optimisation pointless. This is a deliberate deviation, not an oversight.

---

## 8. `COSName` parsing drops the `#` on a premature end of input

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdfparser/COSParser.java`, `parseCOSName`

```java
if (ch2 == -1 || ch1 == -1) {
    LOG.error("Premature EOF in BaseParser#parseCOSName");
    c = -1;
    break;     // breaks before buffer.write(ch)
}
```

**What it does** for a name ending `/A#2` at end of input, the `#` and the `2` are both discarded and the name is `A`. Every other malformed-escape path keeps the `#` as a literal character. a truncated file yields a name that silently differs from what is on disk, rather than an error or a faithful literal.

**What correct would be** consistent with the branch below it, which does `buffer.write(ch)` before continuing.

**In the Go** fixed. `go/pdfbox/pdfparser/objectparser.go`, `ParseCOSName`. `ParseCOSName` writes the `#`, and the digit it had if there was one, before it breaks: `/A#2` at the end of input parses as `A#2` where the Java answers `A`. That is what the branch below it already does for a malformed escape, and what a `#` not followed by two hex digits is. Tested by `TestParseCOSNameKeepsAPrematureHash` in `go/pdfbox/pdfparser/javabugfixes_test.go`; the `/A#2` case of `TestParseCOSName` asserted the Java's answer and now asserts this one.

---

## 9. A malformed inline image leaves `inlineImageDepth` stuck at 1

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdfparser/PDFStreamParser.java`, `parseNextToken`, case `'B'`

```java
if (nextToken instanceof Operator)
{
    Operator imageData = (Operator) nextToken;
    ...
    beginImageOP.setImageData(imageData.getImageData());
    inlineImageDepth--;          // only here
}
else
{
    LOG.warn("nextToken {} at position {}, expected {}?!", ...);
    // no decrement
}
```

**What it does** `inlineImageDepth++` runs for every `BI`, but the matching decrement sits inside the branch that found an `ID` operator. When the inline image dictionary ends any other way — end of input, or a token that is neither a `COSName` nor an `Operator` — the counter stays at 1. Every later `BI` in the same content stream then trips the PDFBOX-6038 guard and throws `Nested 'BI' operator not allowed`, even though nothing is nested. one malformed inline image turns every subsequent inline image in the same stream into a hard parse failure. The PDFBOX-6038 guard was added to stop runaway recursion; here it fires on a document that has none.

**What correct would be** decrementing unconditionally once the `BI` handling is over, or tracking the depth with try/finally, so that one broken image does not poison the images after it.

**In the Go** fixed. `go/pdfbox/pdfparser/streamtokenparser.go`, `parseBeginInlineImage` — the decrement is inside the same `if`. The decrement moved out of the branch that handles a complete inline image, so it runs however the image ended. The counter guards against a `BI` nested inside a `BI` (PDFBOX-6038) and a malformed one has ended either way; Java leaves it at 1 and refuses every later `BI` in the stream. Tested by `TestMalformedInlineImageDoesNotBlockTheNextOne` in `go/pdfbox/pdfparser/javabug9_test.go`, over a `BI` whose dictionary ends in a string rather than an `ID`.

---

## 11. `COSString.parseHex` computes a whitespace offset and never uses it

**Where** `pdfbox/src/main/java/org/apache/pdfbox/cos/COSString.java`, `parseHex`

```java
int start = 0;
while (start < end && Character.isWhitespace(hex.charAt(start)))
{
    start++;
}

int length = end - start;
...
for (int i = 0; i < length; i += 2)
{
    int value = 16 * Hex.getHexValue(hex.charAt(i)) + Hex.getHexValue(hex.charAt(i + 1));
```

**What it does** the loop indexes `hex` from zero, not from `start`, so the leading-whitespace offset is computed and then thrown away. Only the *length* of the leading whitespace is honoured, by shortening the run. For `"  4142  "` the loop reads `hex.charAt(0)` and `hex.charAt(1)` — two spaces — and `Hex.getHexValue` returns a negative for each, so `parseHex` throws `Invalid hex string` unless `FORCE_PARSING` is set, in which case it emits `?`. The comment above the block says "skip leading and trailing whitespace"; trailing whitespace is skipped, leading whitespace is not. a hex string written `< 4142 >` is legal — the PDF specification allows whitespace inside the angle brackets — and PDFBox rejects it. The parser never sees this, because `parseCOSHexString` strips whitespace as it scans and hands `parseHex` a clean run of digits, but every other caller passes the string through as it stands.

**What correct would be** indexing from `start`: `hex.charAt(start + i)` and `hex.charAt(start + i + 1)`, and likewise `hex.charAt(start + length)` in the uneven-length branch.

**In the Go** fixed. `go/pdfbox/cos/string.go`, `ParseHexString`, indexes from `start`, as Apache now does. This entry called the defect unobservable and that was wrong: only the *length* of the leading whitespace was honoured, so a hex string written with leading whitespace parses to different bytes either way. Found while confirming the 2026-12-12 sync entry by entry; see [`tasks/sync-trunk-2026-12-12.md`](tasks/sync-trunk-2026-12-12.md).

---

## 13. `GlyphList.loadList` stops at the first stream that is not ready

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/font/encoding/GlyphList.java`, `loadList`.

```java
try (BufferedReader in = new BufferedReader(new InputStreamReader(input, StandardCharsets.ISO_8859_1)))
{
    while (in.ready())
    {
        String line = in.readLine();
```

**What it does** `BufferedReader.ready()` reports whether the *next read will not block*, not whether the stream has more data. The loop therefore ends both at end of input and at any point where the reader has drained its buffer and the underlying stream has nothing available yet. The glyph list is then silently short: no exception, no log line, just names that resolve to null from there on. the two shipped lists come off the classpath, where `ready()` is true until the end, so the bundled path is unaffected. But both constructors are public and take an arbitrary `InputStream`: `GlyphList(InputStream, int)` and `GlyphList(GlyphList, InputStream)`. A caller handing it a socket, a pipe, or a slow decompressing stream gets a truncated glyph list and no indication of it. `LegacyPDFStreamEngine` uses the second constructor to add `additional.txt` on top of the Adobe Glyph List.

**What correct would be** the ordinary idiom the class already half-writes, since it null-checks `line` inside the loop anyway:

```java
String line;
while ((line = in.readLine()) != null)
```

**In the Go** not carried, and cannot: Go has no `ready()`, and there is nothing to emulate it with -- a `bufio.Scanner` reads to end of input. `go/pdfbox/pdmodel/font/encoding/glyphlist.go`, `loadList`, therefore reads the whole stream. For every input this library actually passes -- the embedded files -- the two behave identically.

---

## 22. `KerningTable.read` can never take its version 1 branch

**Where** `fontbox/src/main/java/org/apache/fontbox/ttf/KerningTable.java`, `read`.

**What it does** it reads the table version, then switches on it: every Apple-format 'kern' table is skipped with "unsupported kerning table version: 65536", so a font that carries only that format has no kerning at all. `KerningTable.getHorizontalKerningSubtable` then returns null and the caller falls back to no kerning, which is silent.

```java
int version = data.readUnsignedShort();
if (version != 0)
{
    version = (version << 16) | data.readUnsignedShort();
}
int numSubtables = 0;
switch (version)
{
    case 0:
        numSubtables = data.readUnsignedShort();
        break;
    case 1:
        numSubtables = (int) data.readUnsignedInt();
        break;
    default:
        LOG.debug("Skipped kerning table due to an unsupported kerning table version: {}",
                version);
        break;
}
```

The two 'kern' formats differ in their header: the Microsoft one begins with a uint16 version of 0 followed by a uint16 count, and the Apple one with a 16.16 fixed version of 0x00010000 followed by a uint32 count. The read above is built to tell them apart, and the first half works: a zero first word leaves the version 0, a non-zero one is shifted up by sixteen and OR'd with the next word, which turns Apple's `00 01 00 00` into 0x00010000.

Then `case 1` asks for the *decimal* 1. By that point the version is either 0 or at least 0x10000 — `version << 16` with a non-zero `version` cannot be less than 65536 — so nothing reaches it.

**What correct would be** `case 0x10000`.

**In the Go** kept. `go/fontbox/ttf/kerning.go`, which switches on `1` with a comment saying so. The port also narrows the count to a signed 32-bit int, as Java's cast does, so that the two would behave the same if the branch were ever reached — without the narrowing a Go `int` stays positive and the count is used to size an allocation. Fixing it is new functionality. Making the dead branch live means implementing the version 1 kerning subtables, which neither tree has. That is a port task with a specification behind it, not a defect fix.

---

## 42. `StandardStructureTypes.types` collects itself

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/documentinterchange/taggedpdf/StandardStructureTypes.java`:

```java
public static final List<String> types = new ArrayList<>();
static
{
    Field[] fields = StandardStructureTypes.class.getFields();
    for (Field field : fields)
    {
        if (Modifier.isFinal(field.getModifiers()))
        {
            try
            {
                types.add(field.get(null).toString());
            }
            ...
```

**What it does** `types` is itself a public final field, so `getFields` answers it too and the loop adds `types.toString()` to `types`. The list therefore holds one entry that is not a structure type, and which entry that is depends on where `types` falls in `Class.getFields`, whose order the Java language does not define: first gives `"[]"`, last gives the whole list printed as one string, anything between gives a partial one. Nothing in PDFBox reads `types`, which is why it has gone unnoticed; a caller that does gets a list it cannot trust to hold only type names.

**What correct would be** The loop wants the `String` constants, so it has to skip anything that is not one --- a `field.getType() == String.class` test, or naming the constants outright.

**In the Go** not carried: Go has no reflection over constants, so there is nothing to enumerate and nothing that could pick itself up. `go/pdfbox/pdmodel/documentinterchange/taggedpdf/standardstructuretypes.go` names the forty-seven types and sorts them, and the comment above `Types` says that the self-referential entry is left out and why. Carrying it would mean inventing an entry whose content Java does not define either.

---

## 47. `SignatureOptions.close` loses the first of two close failures

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/interactive/digitalsignature/SignatureOptions.java`, `close`.

```java
public void close() throws IOException
{
    try
    {
        if (visualSignature != null)
        {
            visualSignature.close();
        }
    }
    finally
    {
        if (pdfSource != null)
        {
            pdfSource.close();
        }
    }
}
```

**What it does** A `finally` that throws replaces the exception already in flight. Where `visualSignature.close()` fails and `pdfSource.close()` then fails too, the caller is told about the second and never hears about the first, which is the one that says the visual signature template was left in a bad state. Little, in practice. Both resources are closed either way, so nothing leaks; only which of two failures reaches the caller differs, and two failing closes in one call is already an unusual state. It is here because it is a difference the port does not reproduce, not because it breaks a file.

**What correct would be** What PDFBox does everywhere else it closes two things: `IOUtils.closeAndLogException(a, LOG, "a", null)` threaded through both, which keeps the first failure and logs the rest. `PDDocument.close`, three classes away, is written that way.

**In the Go** not carried. `go/pdfbox/pdmodel/interactive/digitalsignature/signing.go`, `Close`, keeps the first error and closes both, which is the convention every other `Close` in the port follows and which is what the Java would do if it used its own helper. This is a deliberate divergence, left as it stands.

---

## 48. `PDDocumentCatalog.getAcroForm()` changes the document it is asked to read

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/PDDocumentCatalog.java`, `getAcroForm()` and `getAcroForm(PDDocumentFixup)`.

```java
public PDAcroForm getAcroForm()
{
    return getAcroForm(new AcroFormDefaultFixup(document));
}
```

**What it does** The no-argument accessor applies `AcroFormDefaultFixup`, which is not a read: it walks the form and rewrites it — generating appearance streams where `/NeedAppearances` is set, adopting orphan widgets into fields, adding font resources to `/DR`. Java's own javadoc says so:

> Using `getAcroForm(PDDocumentFixup acroFormFixup)` might change the original content and subsequent calls with `getAcroForm(null)` will return the changed content.

So a caller that reads the form and then asks for it again with `null`, wanting the file as it was, gets the repaired version instead. The catalogue remembers the fixup it applied and never unapplies it.

**What correct would be** A getter that does not mutate, with the repair on a method that says it repairs. The shape is deliberate — it is what makes PDFBox read broken forms out of the box — so this is surprising behaviour rather than a mistake, and it is recorded for the reader who finds a document changed by a call that looked like a read.

**In the Go** kept. `go/pdfbox/pdmodel/interactive/form/catalogacroform.go`, `AcroFormOfCatalog`, applies the same fixup and mutates the same way — **but only when the program has linked `pdmodel/fixup`**, which is a divergence of the port rather than of the Java. "Correct" is a judgement. `getAcroForm()` repairs the document it is asked to read, and its own javadoc says so; a getter that mutates is a design smell rather than a defect, and every caller in both trees is written against the repair having happened. `getAcroForm(null)` is already the way to read without it.

---

## 51. `PDColorSpace.create` drops the resources when it builds a pattern's underlying colour space

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/graphics/color/PDColorSpace.java`, the `/Pattern` arm of `create(COSBase, PDResources, boolean)` that handles an array.

```java
else if (name == COSName.PATTERN)
{
    if (array.size() == 1)
    {
        return new PDPattern(resources);
    }
    else
    {
        return new PDPattern(resources, PDColorSpace.create(array.get(1)));
    }
}
```

**What it does** An uncoloured tiling pattern names its underlying colour space as the second entry of `[/Pattern <colourspace>]`. The method is holding a `PDResources` — it passes it to the `PDPattern` on the very same line — but builds the underlying colour space with the **one-argument** `create`, which is `create(colorSpace, null, false)`. So the underlying space is resolved with no resources at all.

Everything else that recurses in this method passes them on: `PDIndexed`, `PDSeparation` and `PDDeviceN` all take `resources` and hand them to the base colour space they build.

What it costs: `[/Pattern /DeviceRGB]` works, because a device name needs no resources, and `[/Pattern [/ICCBased 5 0 R]]` works, because the array carries itself. `[/Pattern /CS1]`, naming a colour space in the page's `/ColorSpace` dictionary, does not — with `resources` null the name falls past every device arm and out of the bottom of the method, which throws `MissingResourceException`. The default colour space substitutions (`/DefaultRGB` and its two siblings) are skipped for the same reason.

**What correct would be** The Java as it stands, so this entry is closed as not a bug. Viewers disagree on whether the underlying colour space of a `/Pattern` colour space may be given as a resource name. For `[/Pattern /cs2]` with `/cs2 /DeviceRGB` in the page's `/ColorSpace` dictionary, Firefox and Edge draw the uncoloured patterns. Chrome and Adobe Acrobat do not, and a tool that writes PDFs has to stay compatible with them, so it is unlikely to write such a file.

**In the Go** kept. `go/pdfbox/pdmodel/graphics/color/create.go`, the `cos.Pattern` case of `createFromArray`, builds the underlying colour space with the one-argument `Create`, as the Java does, and says so above the line. `[/Pattern /CS1]` fails with `ErrMissingResource` where the Java throws `MissingResourceException`. The Go resolved the name through the resources (`de70d9377`) until this entry was closed.

---

## 52. `XMPSchema.reorganizeAltOrder` dereferences a missing `xml:lang`

**Where** `xmpbox/src/main/java/org/apache/xmpbox/schema/XMPSchema.java`, `reorganizeAltOrder`

```java
if (it.hasNext() && it.next().getAttribute(XmpConstants.LANG_NAME).getValue().equals(XmpConstants.X_DEFAULT))
```

and again in the loop below it:

```java
xdefault = it.next();
if (xdefault.getAttribute(XmpConstants.LANG_NAME).getValue().equals(XmpConstants.X_DEFAULT))
```

`getAttribute` answers null for an alternative that carries no `xml:lang`, and both calls reach straight through it.

**What it does** an `rdf:Alt` whose items have no `xml:lang` is malformed but common, and this is reached from `setUnqualifiedLanguagePropertyValue`, so adding one language to such an alternative fails with a NullPointerException rather than doing something.

**What correct would be** treating a missing qualifier as "not the default language", which is what every other reader of an alternative does.

**In the Go** not carried, quite: `languageOf` in `go/xmpbox/schema/xmpschema.go` answers the empty string where the qualifier is absent, so the comparison is false and the walk continues. Panicking on malformed input, in a library that exists to read malformed input, was the worse of the two; the divergence is recorded here.

---

## 57. `DomXmpParser.parseDescriptionInner` reaches through a null type

**Where** `xmpbox/src/main/java/org/apache/xmpbox/xml/DomXmpParser.java`, `parseDescriptionInner`

```java
PropertyType dtype = checkPropertyDefinition(tm, DomHelper.getQName(property), null);
PropertyType ptype = tm.getStructuredPropMapping(dtype.type()).getPropertyType(name);
```

`checkPropertyDefinition` answers null when the namespace is known but the property is not declared in it -- that is what its callers elsewhere test for -- and `dtype.type()` is read without the test.

**What it does** a structured value holding a property its type does not declare fails with a NullPointerException rather than with the parser's own exception, in both parsing modes.

**What correct would be** the treatment `createProperty` gives the same null: report it in strict mode, and fall back to text in lenient mode.

**In the Go** not carried, quite: `go/xmpbox/xml/domxmpparser.go`, `parseDescriptionInner`, reports the property as `NoType` instead. The parse fails either way, which is the observable behaviour; a panic out of a parser handed malformed input was the worse of the two.

---

## 58. `XMPMetadata.createAndAddPDFAExtensionSchemaWithNS` ignores its argument

**Where** `xmpbox/src/main/java/org/apache/xmpbox/XMPMetadata.java`, `createAndAddPDFAExtensionSchemaWithNS`

```java
public PDFAExtensionSchema createAndAddPDFAExtensionSchemaWithNS(Map<String, String> namespaces)
        throws XmpSchemaException
{
    PDFAExtensionSchema pdfAExt = new PDFAExtensionSchema(this);
    pdfAExt.setAboutAsSimple("");
    addSchema(pdfAExt);
    return pdfAExt;
}
```

The javadoc says "This PDFAExtension is created with specified list of namespaces" and "@throws XmpSchemaException If namespaces list not contains PDF/A Extension namespace URI". The map is never read and nothing is thrown, so the method is `createAndAddPDFAExtensionSchemaWithDefaultNS` with an argument.

**What it does** a caller that passes a namespace map gets a schema that does not have it, with nothing to say the argument was dropped.

**What correct would be** either declaring the namespaces on the schema and checking the extension namespace is among them, or deleting the method.

**In the Go** kept. `go/xmpbox/xmpmetadata_schemas.go`, `CreateAndAddPDFAExtensionSchemaWithNS`, which takes the map, ignores it and says so. "Correct" is a judgement, and the entry's own two answers are why. One is to delete a public method, which is an API decision and not a defect fix. The other needs the map read, and nothing in either tree says which way it runs: `Map<String, String> namespaces` appears exactly once in xmpbox, in this signature, with no caller, no test and no sibling to take the convention from — so whether the keys are prefixes and the values URIs, or the reverse, is a guess, and so is what "declaring the namespaces on the schema" writes. Guessing would turn a call that today answers a working schema into one that can fail, on invented rules. The method keeps Java's behaviour and its comment says the argument is ignored.

---

## 59. `XmpSerializer` cannot write a property whose element had no prefix

**Where** `xmpbox/src/main/java/org/apache/xmpbox/xml/XmpSerializer.java`, `serializeFields`

```java
// PDFBOX-2378: add namespace declaration to the top
if (!field.getPrefix().isEmpty() && field.getNamespace() != null && !field.getNamespace().isEmpty())
```

`getPrefix()` is null for a property parsed from an element written without one — which is what PDFBOX-5835 is about, and what the file `src/test/resources/org/apache/xmpbox/xml/PDFBOX-5835.xml` holds. The guard null-checks `getNamespace()` on the next line and not `getPrefix()` on this one.

**What it does** the packet parses — `DomXmpParserTest.testPDFBox5835` asserts what comes out of it — and then cannot be written back:

**What correct would be** the same null check the neighbouring term already has.

```
NullPointerException: Cannot invoke "String.isEmpty()" because the return value
of "org.apache.xmpbox.type.AbstractField.getPrefix()" is null
```

Reading a document and writing it out again is the module's main use, and for this one it throws an unchecked exception rather than the `XmpSerializationException` its signature declares.

**In the Go** not carried: `Prefix()` answers the empty string where Java answers null, so the test is false and the property is written under its local name. Both halves of the alternative were bad — panicking out of a serializer handed a document that parsed, or writing a name Java never gets to write — and writing it keeps the module usable. `TestSerializingAnUnprefixedPropertyWhereJavaFails` in `go/xmpbox/xml/nullprefix_test.go` pins what the port writes and names this entry.

---

## 60. `XMPSchema.removeUnqualifiedSequenceDateValue` dereferences an empty date

**Where** `xmpbox/src/main/java/org/apache/xmpbox/schema/XMPSchema.java`, `removeUnqualifiedSequenceDateValue`

```java
for (AbstractField tmp : seq.getContainer().getAllProperties())
{
    if (tmp instanceof DateType && ((DateType) tmp).getValue().equals(date))
```

`DateType.getValue()` is null for a property built from a blank string — which is what `<xmp:CreateDate/>` produces, and what PDFBOX-6029 was about — and the `.equals` goes straight through it.

**What it does** a sequence of dates holding one empty element cannot have any element removed: the walk raises NullPointerException at the empty one, whether or not the date being removed is there.

**What correct would be** `date.equals(((DateType) tmp).getValue())`, which is the same comparison with the operands the other way round, or a null check.

**In the Go** not carried: `go/xmpbox/schema/xmpschema.go`, `RemoveUnqualifiedSequenceDateValue`, passes over an element that holds no date. A panic in a remover, over a shape the same module produces from a legal document, was the worse of the two; the divergence is recorded here.

---

## 64. `MemoryUsageSetting.setupMixed`'s javadoc names two equivalences, and neither holds

**Where** `io/src/main/java/org/apache/pdfbox/io/MemoryUsageSetting.java`, both `setupMixed` overloads

```java
 * @param maxMainMemoryBytes maximum number of main-memory to be used; if <code>-1</code> this is the same as
 * {@link #setupMainMemoryOnly()}; if <code>0</code> this is the same as {@link #setupTempFileOnly()}
```

Neither claim survives the private constructor.

`setupMixed(-1)` is `new MemoryUsageSetting(true, true, -1, -1)` and `setupMainMemoryOnly()` is `new MemoryUsageSetting(true, false, -1, -1)`. The constructor copies `useTempFile` through untouched, so the first answers `true` from `useTempFile()` and the second `false`.

`setupMixed(0)` is `new MemoryUsageSetting(true, true, 0, -1)`, and `locUseMainMemory && locMaxMainMemoryBytes == 0` with a temporary file turns `useMainMemory` off — but only after `locMaxMainMemoryBytes` has been set from the argument, so it stays 0. `setupTempFileOnly()` passes `useMainMemory` false from the start, and `useMainMemory ? maxMainMemoryBytes : -1` makes it -1. So the first answers 0 from `getMaxMainMemoryBytes()` and `true` from `isMainMemoryRestricted()`, the second -1 and `false`.

**What it does** the four getters are public API, and the javadoc is what a caller reads before choosing a setup. A caller who believes the -1 equivalence and later branches on `useTempFile()` gets the other branch. Inside `ScratchFile` neither difference changes behaviour — `setupMixed(-1)` leaves `maxMainMemoryIsRestricted` false so no scratch file is opened either way, and both zero cases leave `inMemoryMaxPageCount` at 0 — so nothing in PDFBox itself notices, which is presumably why the javadoc has stood.

**What correct would be** the javadoc saying what these setups do rather than naming another setup they are not equal to, or `setupMixed` delegating to the setup it names.

**In the Go** kept. `go/pdfio/memoryusagesetting.go`, `newMemoryUsageSetting`, is the same arithmetic, and `SetupMixed` says the two claims are false rather than repeating them. `TestMemoryUsageSettingSetupMethods` in `go/pdfio/memoryusagesetting_test.go` holds the four settings apart. "Correct" is a judgement, and half of it is already done. The defect is in a javadoc, not in arithmetic: the private constructor does exactly what it means to, and the two claims about it are what is untrue. Of the entry's two corrects, the first — documentation that says what these setups do rather than naming a setup they are not equal to — is what `SetupMixed`'s comment in `go/pdfio/memoryusagesetting.go` already says. The second, delegating so the claims become true, changes what four public getters answer for two public setups, on the strength of a sentence. What this branch adds is the check: `TestMixedIsNotMainMemoryOnly` and `TestMixedOfZeroIsNotTempFileOnly` in `go/pdfio/javabug64_test.go` hold the four settings apart with the values measured off the running Java, so the record above is testable rather than asserted.

---

## 65. `RandomAccessReadMemoryMappedFile.createView` checks nothing and reaches through the released buffer

**Where** `io/src/main/java/org/apache/pdfbox/io/RandomAccessReadMemoryMappedFile.java`, `createView`

```java
@Override
public RandomAccessReadView createView(long startPosition, long streamLength)
{
    return new RandomAccessReadView(new RandomAccessReadMemoryMappedFile(this), startPosition,
            streamLength, true);
}
```

The private copy constructor it calls begins `mappedByteBuffer = parent.mappedByteBuffer.duplicate()`, and `close()` sets `mappedByteBuffer` to null. So `createView` on a closed source dereferences null. The method does not even declare `throws IOException`, which is the tell: every other method of the class calls `checkClosed` first, and this one has nothing to throw.

**What it does** the two sources are interchangeable behind `RandomAccessRead` and a caller cannot tell which it holds. Closing one and then asking for a view raises `IOException` from one and `NullPointerException` from the other — and an unchecked exception out of a method that declares no checked one will not be caught by a caller handling `IOException`.

**What correct would be** `checkClosed()` as the first line, which is exactly what the sibling `RandomAccessReadBufferedFile.createView` does.

**In the Go** not carried: `go/pdfio/mappedfile.go`, `CreateView`, calls `checkClosed` and answers `ErrClosed`, which is what the sibling answers and what every other method on a closed `MappedFile` answers. The alternative was a nil dereference — a panic — for a caller error the rest of the package reports cleanly. Said where it is, and pinned by `TestMappedFileViewOfAClosedSource`.

---

## 70. `SequenceRandomAccessRead` checks the list it was given, not the list it keeps

**Where** `io/src/main/java/org/apache/pdfbox/io/SequenceRandomAccessRead.java`, the constructor

```java
readerList = randomAccessReadList.stream()
        .filter(r -> { ... return r.length() > 0; ... })
        .collect(Collectors.toList());
if (randomAccessReadList.isEmpty())
{
    throw new IllegalArgumentException("Empty list");
}
currentRandomAccessRead = readerList.get(currentIndex);
```

The filter builds a new list and leaves the argument as it was, so the check says whether the caller passed nothing, not whether anything is left to read. A list that is not empty but holds only zero-length sources passes it, and `readerList.get(currentIndex)` then indexes an empty list.

**What it does** the caller gets `IndexOutOfBoundsException` — unchecked, and about an index — instead of the `IllegalArgumentException("Empty list")` the constructor plainly means to raise. Measured on the constructor in this tree: `null` and `[]` answer `IllegalArgumentException` (`Missing input parameter`, `Empty list`), `[ empty ]` and `[ empty, empty ]` answer `IndexOutOfBoundsException: Index 0 out of bounds for length 0`, and `[ empty, "ab" ]` and `[ "ab" ]` are built. A document does not get there: `PDPage.getContentsForRandomAccess`, the only caller in the library, adds a one-byte `\n` buffer after every content stream it opens, so the list it passes is never all empty — a `/Contents` array of three empty streams opens with length 3. It takes a program that calls the constructor itself with zero-length sources.

**What correct would be** testing `readerList`, which is the list the constructor actually goes on to use. Measured on a copy with `if (readerList.isEmpty())` on that line: `[ empty ]` and `[ empty, empty ]` answer `IllegalArgumentException: Empty list`, and the other four inputs answer as before.

**In the Go** not carried: `go/pdfio/sequenceread.go`, `NewSequenceRead`, checks the sources left after filtering and answers "empty list" when there are none. An index panic for an input the constructor already has an error for was the worse of the two. Said where it is.

**Upstream** not fixed. `eae91d0e9` (PDFBOX-6321, 2026-12-05) moved the check from before the filter to after it and left it testing `randomAccessReadList`. The filter does not change that list, so the check answers the same in either place, and the constructor answers every input as it did before the move: measured on the constructor from before it and on the one in this tree, the six inputs above give the same six answers. `f085c3c44` and `88e192e1c`, the two commits to the file since, did not touch the constructor.

---

## 71. `SequenceRandomAccessRead.close` leaks every source after the first failure

**Where** `io/src/main/java/org/apache/pdfbox/io/SequenceRandomAccessRead.java`, `close`

```java
for (RandomAccessRead randomAccessRead : readerList)
{
    randomAccessRead.close();
}
readerList.clear();
currentRandomAccessRead = null;
isClosed = true;
```

Nothing catches. The first source whose `close` fails ends the loop, so the sources after it are never closed, the list is never cleared and `isClosed` stays false.

**What it does** the sources are files and scratch buffers. A single failing close leaks every handle behind it, and the sequence then answers `isClosed()` false, so a caller retrying the close closes the first ones twice and still never reaches the rest.

**What correct would be** closing all of them and reporting the first failure afterwards — what `IOUtils.closeAndLogException` in the same package exists for.

**In the Go** not carried: `go/pdfio/sequenceread.go`, `SequenceRead.Close`, closes every source, keeps the first error and marks itself closed. Leaking handles to reproduce a `finally` that Java does not have was the worse of the two. Said where it is.

---

## 73. `RandomAccessReadMemoryMappedFile` leaks its channel on a file it refuses

**Where** `io/src/main/java/org/apache/pdfbox/io/RandomAccessReadMemoryMappedFile.java`, the `Path` constructor

```java
fileChannel = FileChannel.open(path, EnumSet.of(StandardOpenOption.READ));
size = fileChannel.size();
// TODO only ints are allowed -> implement paging
if (size > Integer.MAX_VALUE)
{
    throw new IOException(getClass().getName() + " doesn't yet support files bigger than "
            + Integer.MAX_VALUE);
}
```

The channel is opened and then the constructor throws without closing it. No object is returned, so no caller can close it either; the handle is held until the `FileChannel` is finalised.

**What it does** every attempt at a PDF over 2 GB leaks a file handle, and the caller's natural response — catch, log, try the next file — leaks one per attempt. On Windows the file also stays locked against deletion and renaming for as long as the handle is held.

**What correct would be** closing the channel on the way out, or asking `Files.size(path)` before opening anything.

**In the Go** not carried: `go/pdfio/mappedfile.go`, `NewMappedFile`, stats the file and refuses before anything is opened or mapped, which is also the order Java means to be in — it wants the size first and only opens the channel because that is how it asks. Nothing is left open to leak. Said where it is.

---

## 78. `GlyphLayoutDIN91379.pdf` was rendered from a string the test no longer has

**Where** `pdfbox-layout-awt/src/test/resources/pdf/GlyphLayoutDIN91379.pdf`, against `GlyphLayoutDin91379Test.LATIN_CHARS_DIN_91379`.

**What it does** twenty of the reference PDF's forty-one lines end with a space glyph. No line of `LATIN_CHARS_DIN_91379` ends with a space: every one of them ends `...\n"`, checked byte by byte. The PDF was rendered from an earlier spelling of the string and has not been regenerated since the spaces were taken out.

`testGlyphLayoutDin91379` still passes, because `TestBase.checkRenderIdent` renders both documents and compares pixels, and a space at the end of a line paints nothing. The reference is stale in the one way that comparison cannot see.

**What correct would be** regenerating the PDF from the current string, which is what `target/GlyphLayoutDIN91379.pdf` already is on every run — the test writes it and then compares. Nothing in the Java's behaviour is wrong; the resource is.

**In the Go** not carried: there is nothing to carry. It is recorded because a Go test does compare against that PDF and had to be told to ignore it. `go/pdfbox/glyphlayout/reference_test.go`, `movingFields`, drops a trailing space glyph from both sides, and says why.

---

## 80. `TIFFUtil.updateMetadata` looks for the IFD in a node it has just built

**Where** `tools/src/main/java/org/apache/pdfbox/tools/imageio/TIFFUtil.java`, `updateMetadata`.

```java
IIOMetadataNode root = new IIOMetadataNode(metaDataFormat);
IIOMetadataNode ifd;
NodeList nodeListTIFFIFD = root.getElementsByTagName("TIFFIFD");
if (nodeListTIFFIFD.getLength() == 0)
{
    ifd = new IIOMetadataNode("TIFFIFD");
    root.appendChild(ifd);
}
else
{
    ifd = (IIOMetadataNode) nodeListTIFFIFD.item(0);
}
```

`root` is a node constructed on the line above and nothing has been appended to it, so `getElementsByTagName` can only answer an empty list. The `else` branch is unreachable, and the code reads as though it were looking for an IFD the writer had already put there.

**What it does** It does not, in output: the method ends in `metadata.mergeTree(metaDataFormat, root)`, and merging a tree that carries one fresh IFD full of new fields has the same effect as merging a tree built from the existing one. The bug is that the branch is dead, so a reader cannot tell whether the fields are being added to an IFD or replacing one, and a later change that depended on the answer would be wrong.

**What correct would be** `metadata.getAsTree(metaDataFormat)`, which is what the sibling method `debugLogMetadata` two lines earlier calls to get a tree with something in it. The `if`/`else` then does what it looks like it does.

**In the Go** not carried, and it cannot: `go/tools/imageio/tiff.go` writes the directory itself rather than merging into a plugin's metadata tree, so there is no tree to read and no branch to leave dead. The five fields `updateMetadata` adds -- XResolution, YResolution, ResolutionUnit, RowsPerStrip, Software, plus PhotometricInterpretation for a bitonal image -- are all written, which is the whole of what the method achieves.

---

## 81. The BMP resolution `TestImageIOUtils` asserts is written only by a test-scope dependency

**Where** `tools/src/main/java/org/apache/pdfbox/tools/imageio/ImageIOUtil.java`, `writeImage`, against `tools/pom.xml` and `tools/src/test/java/org/apache/pdfbox/tools/imageio/TestImageIOUtils.java`, `checkBmpResolution`.

The test writes a BMP and reads the two pixels-per-metre fields out of the header by hand, because "BMP reader doesn't work":

```java
int pixelsPerMeter = Integer.reverseBytes(dis.readInt());
int actualResolution = (int) Math.round(pixelsPerMeter / 100.0 * 2.54);
assertEquals(expectedResolution, actualResolution, "X resolution doesn't match ...");
```

`ImageIOUtil` writes that resolution for a format that is neither TIFF nor JPEG only through this guard:

```java
if (!metadata.isReadOnly() && metadata.isStandardMetadataFormatSupported())
{
    setDPI(metadata, dpi, formatName);
}
```

and it chooses the writer with a loop whose whole purpose is to find one for which that guard passes -- "Loop until we get the best driver, i.e. one that supports setting dpi in the standard metadata format; however we'd also accept a driver that can't, if a better one can't be found".

**Measured on JDK 17.0.19 with nothing but `log4j-api` on the class path**: `com.sun.imageio.plugins.bmp.BMPImageWriter` is the only BMP writer, its `getDefaultImageMetadata` answers `readOnly=true`, `setDPI` is skipped, and `ImageIOUtil.writeImage(image, "bmp", out, 36)` on an 8x6 `TYPE_INT_RGB` gives 198 bytes whose `biXPelsPerMeter` and `biYPelsPerMeter` -- bytes 38 to 45 -- are all zero. The test's `round(0 / 100.0 * 2.54)` is 0, and it asserts 36.

The assertion nonetheless holds when Maven runs it, and the reason is in `tools/pom.xml`:

```xml
<dependency>
    <groupId>com.github.jai-imageio</groupId>
    <artifactId>jai-imageio-core</artifactId>
    <version>${jai.version}</version>
    <scope>test</scope>
</dependency>
```

JAI Image I/O Tools registers a BMP writer of its own whose metadata is writable, the loop prefers it, and `setDPI` runs. **The scope is `test`.**

**What it does** The test passes and the shipped code does not do what it tests. `pdfbox-tools` at runtime has neither JAI jar -- they are not compile or runtime dependencies -- so every BMP `PDFToImage` writes for a user says its resolution is zero, and the one assertion standing behind "the BMP carries its resolution" was made in an environment the user does not have.

**What correct would be** either promoting the dependency out of test scope, or writing the two header fields without going through a plugin's metadata, or saying in `ImageIOUtil`'s javadoc that a BMP carries its resolution only with JAI on the class path -- the javadoc says exactly that about TIFF two paragraphs earlier and says nothing about BMP.

**In the Go** not carried. `go/tools/imageio/bmp.go` writes the pixels per metre into the header always, which is what the Java's test asserts and what its writer loop is reaching for. There is no plugin registry in Go and so no writer whose metadata is read-only; the port is the JAI-present behaviour, and `TestWriteImageFormats` asserts the resolution for BMP because the Java test does.

---

## 85. `TilingPaint.ceiling` is a floor, and its javadoc says otherwise

**Where** `pdfbox/src/main/java/org/apache/pdfbox/rendering/TilingPaint.java`, the private static `ceiling`.

```java
/**
 * Returns the closest integer which is larger than the given number.
 * Uses BigDecimal to avoid floating point error which would cause gaps in the tiling.
 */
private static int ceiling(double num)
{
    BigDecimal decimal = BigDecimal.valueOf(num);
    decimal = decimal.setScale(5, RoundingMode.CEILING); // 5 decimal places of accuracy
    return decimal.intValue();
}
```

`setScale(5, CEILING)` rounds up at the **fifth decimal place**, not to a whole number, and `intValue()` then truncates toward zero. So every value below the next whole number stays where it was:

```
ceiling(3.0)         = 3
ceiling(3.2)         = 3
ceiling(3.5)         = 3
ceiling(3.9)         = 3
ceiling(2.999999999) = 3
ceiling(0.5)         = 0
```

measured, not reasoned about. What the method computes is a **floor with a tolerance of 1e-5** -- which is a reasonable thing to want, and is what the second sentence of the javadoc describes -- but it is not what the first sentence says, and it is not what the name says.

**What it does** `getImage` uses it for the tile raster's size:

**What correct would be** `setScale(0, RoundingMode.CEILING)`, if the name and the first line of the javadoc are the intent. If the tolerance is the intent, the name and that line are wrong.

```java
int rasterWidth = Math.max(1, ceiling(width));
int rasterHeight = Math.max(1, ceiling(height));
```

A tile that measures 3.9 device pixels across is rasterized 3 pixels wide and then stretched over 3.9 by the TexturePaint, so a pattern loses up to most of a pixel of resolution in each direction. It does not leave gaps -- TexturePaint maps the image onto the anchor rectangle whatever size it is, which is why this has never been visible as the "gaps in the tiling" the comment is guarding against.

**In the Go** fixed. `go/pdfbox/rendering/raster/tiling.go`, `tilingCeiling`, which computed `int(math.Ceil(num*1e5) / 1e5)` -- the same two steps -- with the comment saying it is not a ceiling and why it was written that way. `tilingCeiling` rounds up at the fifth decimal place and then takes the **ceiling** rather than the truncation, which is the reading that satisfies both sentences of the javadoc: 3.9 becomes 4, and a width that should have been whole and came out as 2.999999999 stays 3 rather than buying an extra pixel from a float error. Tested by `TestTilingCeilingRoundsUp` in `go/pdfbox/rendering/raster/javabug85_test.go`, which keeps the Java's answer beside each corrected one; `TestTilingCeilingIsAFloor` in `tiling_test.go` used to assert the defect and is gone, with a line there saying where its values went.

What it costs is that a tiling pattern no longer matches PDFBox pixel for pixel where its tile does not land on whole pixels: a tile of one resolution cannot agree with one of another, whatever is done with it afterwards. `testdata/patternscale.pdf` is that case and `TestAScaledTilingPatternRendersAsThePortMeansTo` pins it. The pixel counts for that page — as merged, with this fix reverted, and what is left over that is not this fix — are measured on `track/raster`.

---

## 89. `PublicKeySecurityHandler` copies a 256-bit key out of a 160-bit digest for an encryption version it does not implement

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/encryption/PublicKeySecurityHandler.java`, `prepareForDecryption`.

The key length comes from the default crypt filter's `/Length`, or the encryption dictionary's, and the digest from the version:

```java
int encryptionVersion = encryption.getVersion();
if (encryptionVersion == 4 || encryptionVersion == 5)
{
    ...
    if (encryptionVersion == 4)
    {
        mdResult = MessageDigests.getSHA1().digest(sha1Input);
    }
    else
    {
        mdResult = MessageDigests.getSHA256().digest(sha1Input);
    }
    ...
}
else
{
    mdResult = MessageDigests.getSHA1().digest(sha1Input);
}

// we have the encryption key ...
setEncryptionKey(new byte[getKeyLength() / 8]);
System.arraycopy(mdResult, 0, getEncryptionKey(), 0, getKeyLength() / 8);
```

**What it does** A version other than 4 or 5 gets a 20-byte SHA-1 digest, whatever key length was asked for. Where that is more than 160 bits, the copy reads past the digest and `ArrayIndexOutOfBoundsException` comes out of `Loader.loadPDF` — an unchecked exception, where every other refusal of an encryption dictionary is an `IOException`.

ISO/TS 32003 adds `/V 6` with the `AESV4` crypt filter method, AES-256 in GCM mode, and iText writes it for certificate encryption. Four of its test PDFs are such documents: `kernel/crypto/securityhandler/PubSecHandlerUsingAesGcmTest/externalFile.pdf` and `invalidCryptFilter.pdf`, in `itext-java` and in `itext-dotnet`, each `/V 6`, `/CFM /AESV4`, `/Length 256`. Opened with the certificate and key iText's test decrypts them with, PDFBox answers `ArrayIndexOutOfBoundsException: arraycopy: last source index 32 out of bounds for byte[20]` at line 288.

**What correct would be** refusing a version the handler does not implement with an `IOException` before deriving a key, the way `StandardSecurityHandler` answers "Unknown Encryption Revision" for a revision it does not know.

**In the Go** carries it. `go/pdfbox/pdmodel/encryption/publickeysecurityhandler.go`, `PrepareForDecryption`: `copy(h.EncryptionKey(), mdResult[:h.KeyLength()/8])` panics on the same four files with "slice bounds out of range [:32] with capacity 20". `cmd/corpus` writes that panic to the open column, as JavaCorpus writes the exception, so the corpus comparison reports neither side opening them. Pinned by `TestVersion6CertificateEncryptionReadsPastTheDigest` in `go/pdfbox/pdmodel/encryption/javabug89_test.go`, on `TestPublicKeyEncryption`'s own `AESkeylength256.pdf` with its `/V 5` written `/V 6`, which PDFBox refuses with the same exception at the same line.

---

## 90. `PDStream.getFilters` hands back an unresolved reference as a `COSName`

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/common/PDStream.java`, `getFilters`, against `COSArray.toList` and `COSStream.getFilterList` in `pdfbox/src/main/java/org/apache/pdfbox/cos/`.

```java
public List<COSName> getFilters()
{
    COSBase filters = stream.getFilters();
    if (filters instanceof COSName)
    {
        return Collections.singletonList((COSName) filters);
    } 
    else if (filters instanceof COSArray)
    {
        return (List<COSName>)((COSArray) filters).toList();
    }
    return Collections.emptyList();
}
```

`toList` answers `new ArrayList<>(objects)` — the array's entries as they were parsed, so an entry written as an indirect reference is a `COSObject`. The cast to `List<COSName>` is unchecked, so nothing fails here: the caller fails, at the first `getName()`, with `ClassCastException: class org.apache.pdfbox.cos.COSObject cannot be cast to class org.apache.pdfbox.cos.COSName`. It is an unchecked exception, where every other refusal of a stream's filters is an `IOException`.

**What it does** `/Filter` may be written as an indirect reference — nothing in the stream dictionary's definition forbids one — and qpdf keeps a document for exactly that, `indirect-filter-out-0.pdf`, whose image XObject carries `/Filter [ 7 0 R ]` with `7 0 obj /DCTDecode endobj`. PDFBox cannot read that image either way, and the two ways fail differently: it is the difference between "this document uses DCTDecode" and a `ClassCastException` out of the caller's own line, on a document written the way the specification allows. Found by the corpus comparison of images: `go/testdata/corpus/qpdf/indirect-filter-out-0.pdf` is a file whose images facet PDFBox cannot describe at all.

- `COSStream.getFilterList`, which decoding goes through, reads the entry with `filterArray.get(i)` rather than `getObject(i)` and refuses it with `IOException: Forbidden type in filter array: org.apache.pdfbox.cos.COSObject`.
- `PDStream.getFilters`, which is public API and which callers use to ask what a stream is encoded with, hands the `COSObject` out as a `COSName`.

So a document PDFBox will not decode also breaks a caller that only asked what the filters are, and breaks it with an unchecked exception thrown inside the caller's own code rather than inside PDFBox.

**What correct would be** reading each entry with `getObject(i)`, which resolves a reference, in both places — that is what everything else that reads a name out of a COS array does, `PDColorSpace.create` and `PDFont.getSubtype` among them. Refusing an entry that is still not a name belongs in `getFilterList`, where the refusal already is, and `getFilters` should skip it rather than claim it is a name.

**In the Go** fixed. `go/pdfbox/cos/stream.go`, `filterList`, dereferences each entry with `GetObject`, and `go/pdfbox/pdmodel/common/pdstream.go`, `Filters`, leaves out an entry that is not a name. Pinned by `go/pdfbox/cos/pdfbox6321filter_test.go`. The port carried the refusal until then, `Get(i)` and all: the corpus comparison showed the same document failing to decode on both sides, PDFBox with "Forbidden type in filter array: org.apache.pdfbox.cos.COSObject" and the port with "cos: forbidden type in filter array at 0: *cos.Object".

`go/pdfbox/pdmodel/common/pdstream.go`, `Filters`, does **not** carry the second half: it reads each entry with `GetObject(i)`, so an indirect `/DCTDecode` answers as `DCTDecode`. A Go slice of `*cos.Name` cannot hold a `*cos.Object` at all — the unchecked cast has no equivalent — and the choice was between answering the name and answering a nil entry that panics when the caller reads it. The port answers the name. Pinned by `TestFiltersResolveAnIndirectName` in `go/pdfbox/pdmodel/common/javabug90_test.go`.

**Three files reach it, not one.** This entry said "the only file of 40,255", which came from the classification of a sample of 313 files rather than from the whole run — see [`TESTDATA.md`](TESTDATA.md), "Twelve facets against the Java". `track/testdata-qpdf` compared the images facet over all 717 of qpdf's documents and found `indirect-filter.pdf`, `indirect-filter-out-0.pdf` and `indirect-filter-out-1.pdf`, each with the same `ClassCastException` from PDFBox and each described by the port. All three were already on disk when the sample was taken; the sample simply did not hold them.

---

## 91. A type 4 function with too few outputs takes the whole page down, not the shading

**Where** `pdfbox/src/main/java/org/apache/pdfbox/pdmodel/common/function/PDFunctionType4.java`, `eval`.

```java
//Extract the output values
int numberOfOutputValues = getNumberOfOutputParameters();
int numberOfActualOutputValues = context.getStack().size();
if (numberOfActualOutputValues < numberOfOutputValues)
{
    throw new IllegalStateException("The type 4 function returned "
            + numberOfActualOutputValues
            + " values but the Range entry indicates that "
            + numberOfOutputValues + " values be returned.");
}
```

The check itself is right: a PostScript calculator function whose program leaves fewer values than `/Range` asks for cannot be evaluated. What is wrong is the exception it throws. `IllegalStateException` is unchecked, and `eval` is reached from a paint context being built:

```
PDFunctionType4.eval
PDShading.evalFunction
TriangleBasedShadingContext.evalFunctionAndConvertToRGB
TriangleBasedShadingContext.calcPixelTable
PatchMeshesShadingContext.calcPixelTableArray
TriangleBasedShadingContext.createPixelTable
PatchMeshesShadingContext.<init>
Type6ShadingContext.<init>
Type6ShadingPaint.createContext
sun.java2d.pipe.AlphaPaintPipe.startSequence
```

Nothing on that stack catches it. `eval` declares `throws IOException` and every caller handles one, so an `IOException` here would have been logged and the shading skipped; the unchecked throw goes past all of them, out of Java2D's paint pipe, out of `PageDrawer`, out of `PDFRenderer.renderImage`, and **the page is lost** -- not the shading, the page, including everything already drawn on it and everything that would have followed.

**Measured**, on PDFium's `testing/resources/pixel/bug_440028542.pdf`, whose type 6 shading names a function whose whole program is `{ dup }` against a `/Range` of three components: one input in, two values out, three wanted. The stack above is that file's, from a JDK 17 run; `PDFRenderer.renderImage(0, 1)` throws and returns nothing.

**What it does** it is the difference between a page with a hole in it and no page. The document is a crash regression PDFium keeps because it once broke PDFium, so the file is malformed on purpose; what a library does with it is a choice, and PDFBox's is to lose everything on the page.

**What correct would be** an `IOException`, which is what the method already says it throws and what every caller on that stack is written for. PDFBox's own convention for malformed content is one level up and explicit: `PDFStreamEngine.operatorException` swallows `MissingResourceException`, `MissingOperandException` and `MissingImageReaderException` so that one bad operator does not end a page. A function that cannot be evaluated is the same kind of defect in the same kind of document, and a shading that cannot paint should leave its pixels alone. Measured on a copy of the Java in this tree with `throw new IOException(` at that throw: `PDFRenderer.renderImage(0, 1)` on `bug_440028542.pdf` returns the 200x200 image, and `Type6ShadingPaint` logs "An error occurred while painting" with that exception.

**In the Go** kept. `go/pdfbox/pdmodel/common/function/pdfunctiontype4.go`, `Eval`, panics with the Java's message and a comment saying the Java throws `IllegalStateException`, which is unchecked -- faithful to the line. `update/sync-original-update`. The panic for too few output values stays where it is, because the Java's `IllegalStateException` stays unchecked and the Java is the specification. What that branch did change is the two failures beside it: `Eval` recovers the panics wrapping `type4.ErrEmptyStack` and `type4.ErrWrongType` and returns them as errors, which is PDFBOX-6320. So a program that runs out of operands, or adds a boolean, now loses its shading where it used to take the page, and a program that leaves too few values still takes the page — the defect this entry is about. The limits of PDFBOX-6362 raise `type4.ErrIllegalState`, which `Eval` returns as an error as well. Tested by `TestEvalWithTooFewOutputValuesStillPanics` in `go/pdfbox/pdmodel/common/function/pdfbox6320_test.go`, beside the two tests that pin the new errors.

It is **not reached on that document**, though, and the reason is a second difference rather than this one: the file's `/Decode` gives the shading's parameter a range of plus and minus `FLT_MAX`, and the port's mesh paints no pixel at all for it, so the function is never asked and the page comes out white where PDFBox's is lost. Evaluating the function directly, on the same document, raises the same error on both sides -- measured with a scratch harness over object `6 0`. So what is untested is the carry: no document is yet known whose mesh the port paints *and* whose function is short, which is what it would take to see the port take a page down the way the Java does.

**Upstream** not fixed. PDFBOX-6320 (`7611f9329`, 2026-11-19), in the sync of 2026-11-21, wrapped `instructions.execute(context)` in a catch for `EmptyStackException` and `ClassCastException` and rethrows them as `IOException` — the answer this entry asks for, two statements above the throw it is about. PDFBOX-6362 (`803b88270`, 2026-12-03) added `IllegalStateException` to that catch, for the limits it put on the stack, the executed instructions and the nesting inside `execute`. The throw this entry is about is below the `try` block (`PDFunctionType4.java:89`), so the catch does not reach it: the `IllegalStateException` for too few output values is untouched and still unchecked, and the page is still lost. Measured on the Java in this tree: `{ dup }` against a `/Range` of three raises `IllegalStateException` out of `eval`, where an empty stack, a wrong operand type and a stack over 1000 entries all come out as `IOException`; and `PDFRenderer.renderImage(0, 1)` on `bug_440028542.pdf` throws it from `Type6ShadingPaint.createContext`, on the stack above. The Go follows both commits and leaves the same throw alone: `Eval` returns the three failures as errors, and the panic for too few output values stays.

---

## 93. Type 4 comparisons compare two integers as `float`

**In the Go** fixed. `go/pdfbox/pdmodel/common/function/type4/relationaloperators.go`: `eq`, `ne`, `ge`, `gt`, `le` and `lt` all compare as `float64`. `807fe8863` moved the first five, following `47d20cb71`; `lt` stayed on `float32` until `34e57022e`, which follows `78b2bdb16`. Tested by `pdfbox6331compare_test.go` in that directory, which asks each of the six about 16777216 and 16777217.

**Upstream** fixed, in two commits. `47d20cb71` (PDFBOX-6331) moved `Eq`, `Ge`, `Gt` and `Le` onto `doubleValue()` and left `Lt` on `floatValue()`; `78b2bdb16` moved `Lt` as well, its message saying it was forgotten in the first. The Java in this tree has both: `Eq`, `Ge`, `Gt`, `Le` and `Lt` all read `doubleValue()` (`RelationalOperators.java:53`, `90`, `102`, `114`, `126`). Measured on the six operators with 16777216 and 16777217 in both orders: the file from before `78b2bdb16` answers `lt` false for 16777216 against 16777217, which is wrong, and the file in this tree answers it true; every other answer is the same in both.

---

## 94. `XMPSchema.setUnqualifiedLanguagePropertyValue` dereferences a missing `xml:lang`

**Where** `xmpbox/src/main/java/org/apache/xmpbox/schema/XMPSchema.java`, `setUnqualifiedLanguagePropertyValue`

```java
if (child.getAttribute(XmpConstants.LANG_NAME).getValue().equals(language))
```

**What it does** `getAttribute` answers null for an item that carries no `xml:lang`, and the loop reaches straight through it. The two readers of the same qualifier beside it ask first, at lines 1087 and 1123. every multilingual setter goes through this method, so adding a language to an `rdf:Alt` whose first item has no `xml:lang` raises NullPointerException rather than adding it.

**What correct would be** what those two do: treat an absent qualifier as "not this language".

**In the Go** not carried: `languageOf` in `go/xmpbox/schema/xmpschema.go` answers the empty string for an absent qualifier. The same divergence entry 52 records.

**Upstream** fixed. Apache `e6071ae77`, PDFBOX-6321, guarded `reorganizeAltOrder` — entry 52 — and left this caller alone. `eddffeada` (svn r1942335) then read the qualifier into a local and skipped an item that has none, at the line this entry quotes. Its git message says PDFBOX-6421; the revision is listed under PDFBOX-6321, in comment 18166578. It is newer than the Java in this tree, which ends at `88e192e1c` (2026-12-18) and still dereferences at `XMPSchema.java:1033`. Measured: `setTitle("fr", "Titre")` on an `rdf:Alt` whose only item has no `xml:lang` raises NullPointerException on the file in this tree, and adds the title on the same file with only that change applied. See [`tasks/sync-trunk-2026-12-12.md`](tasks/sync-trunk-2026-12-12.md).

