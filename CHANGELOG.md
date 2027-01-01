## 0.12.0 (2025-03-08)

### Feat

- Allow specifying the country as part of the location

## 0.11.14 (2025-02-20)

### Perf

- :arrow_up: Bump versions

## 0.11.13 (2025-01-25)

### Fix

- Overwrite wasm_exec files if needed

## 0.11.12 (2025-01-25)

### Fix

- :green_heart: Update go.sum & README, to allow build to work

## 0.11.11 (2025-01-25)

### Fix

- :art: Fix lint issue with Github Action

## 0.11.10 (2025-01-25)

### Fix

- :green_heart: Copy correct wasm & service worker exec files

## 0.11.9 (2025-01-25)

### Fix

- :green_heart: Install TinyGo before build

## 0.11.8 (2025-01-25)

### Fix

- :green_heart: Install QTC binary before build

## 0.11.7 (2025-01-25)

### Fix

- :bug: Fix build bug, makes qtc available & generates after go mod

## 0.11.6 (2025-01-25)

### Refactor

- :zap: Swap templating library & compile WASM with TinyGo

## 0.11.5 (2025-01-06)

### Fix

- **postoffice**: Show useful errors on failure

## 0.11.4 (2025-01-06)

### Fix

- **postoffice**: :bug: Detect & give reasonable error when input image too large

## 0.11.3 (2025-01-06)

### Fix

- **postoffice**: Simplify HTML output & fix flip none output

## 0.11.2 (2025-01-05)

### Fix

- **postoffice**: :bug: Allow decimals on lat/long input

## 0.11.1 (2025-01-05)

### Fix

- **postoffice**: Switch to local wasm_exec.js and sw.js

## 0.11.0 (2024-12-19)

### Feat

- **postoffice**: Allow selection of secrets in PostOffice
- **postoffice**: Show front/back image when chosen

### Fix

- **postoffice**: Fix .only-empty to only show without items

## 0.10.5 (2024-12-18)

### Fix

- Update TODO.md

## 0.10.4 (2024-12-18)

### Fix

- Move experimental marker to the right

## 0.10.3 (2024-12-18)

### Fix

- Move Checkboxes to the right side

## 0.10.2 (2024-12-18)

### Fix

- **postoffice**: Stop loading after downloading a file

## 0.10.1 (2024-12-18)

### Fix

- **postoffice**: Hide output when restarting form

## 0.10.0 (2024-12-18)

### Feat

- **postoffice**: Add loading spinner while creating
- **postoffice**: Show only the appropriate flip choices
- **postoffice**: :art: Style the Postoffice

## 0.9.3 (2024-12-18)

### Fix

- Use Upload Pages Artifact action

## 0.9.2 (2024-12-18)

### Fix

- Deploy static postoffice to Github Pages

## 0.9.1 (2024-12-18)

### Fix

- **postoffice**: :bug: Forgot to merge extra git chunk

## 0.9.0 (2024-12-18)

### Feat

- **postoffice**: Allow noJS friendly web response

### Fix

- :bug: Prevent segfault extracting empty lat/long from XMP

## 0.8.4 (2024-12-18)

### Fix

- Swap back to WebP as default transparent/lossless format for web

## 0.8.3 (2024-12-18)

### Fix

- :bug: Fix WebP XMP padding byte issue
- :bug: Correct the CRC32 calculated for the iTXt PNG chunk

## 0.8.2 (2024-12-17)

### Fix

- Prevent segfault when no SentOn date

## 0.8.1 (2024-12-17)

### Fix

- Handle finding -only images as part of a component bundle

## 0.8.0 (2024-12-17)

### Feat

- :technologist: Add the postcards info command

### Fix

- Prevent empty fields from appearing in YAML
- :poop: Custom image decoder selection

## 0.7.9 (2024-12-17)

### Fix

- Prevent flip for single-sided cards

## 0.7.8 (2024-12-16)

### Fix

- :bug: Set the *right* HTML codes for annotations

## 0.7.7 (2024-12-16)

### Fix

- Correct HTML output for underline Annotation

## 0.7.6 (2024-12-16)

### Fix

- :bug: Correctly half the web decoder's FrontSize.PxHeight

## 0.7.5 (2024-12-16)

### Fix

- :bug: Correct TIDD width/height ordering on EXIF read

## 0.7.4 (2024-12-16)

### Fix

- **border-detector**: :bug: Fix incorrect scaling threshold value

## 0.7.3 (2024-12-16)

### Fix

- Align chunks with even offsets

## 0.7.2 (2024-12-16)

### Perf

- :arrow_up: Upgrade dependencies

## 0.7.1 (2024-12-16)

### Fix

- Improve transparency algorithm
- Allow ignoring transparency and removing border

### Refactor

- :art: Break border removal into own file

## 0.7.0 (2024-12-14)

### Feat

- :lipstick: Add Underline annotation style

## 0.6.9 (2024-12-14)

### Fix

- Work around Goreleaser brew.ids issue

## 0.6.8 (2024-12-14)

### Fix

- Allow different binary counts

## 0.6.7 (2024-12-14)

### Fix

- Ensure binaries have the same count

## 0.6.6 (2024-12-14)

### Fix

- Remove unneeded rm command in build

## 0.6.5 (2024-12-14)

### Fix

- :construction_worker: Ensure the build can complete, even with WASM in the www/postoffice dir

## 0.6.4 (2024-12-14)

### Fix

- Update TODO & force a build

## 0.6.3 (2024-12-14)

### Fix

- 👷‍♂️ Correct order of builds in Github Actions

## 0.6.2 (2024-12-14)

### Fix

- 👷‍♂️ Fix "Unknown flag --id"

## 0.6.1 (2024-12-14)

### Fix

- :construction_worker: Don;t push service worker to homebrew

## 0.6.0 (2024-12-14)

### Feat

- :construction: Add web-based postcard maker, including WASM
- :construction: Support WASM as compilation target

### Fix

- Add inputs for all postcard metadata

## 0.5.0 (2024-12-13)

### Feat

- :children_crossing: Allow USDZ creation without OpenUSD

## 0.4.0 (2024-12-11)

### Feat

- :necktie: Allow XMP as component input

### Fix

- :white_check_mark: Add YAML tests and fix discovered issue

## 0.3.0 (2024-12-10)

### Feat

- Allow ignoring transparency

### Fix

- :adhesive_bandage: Collect the physical & pixel size from XMP

## 0.2.4 (2024-12-10)

### Fix

- :construction_worker: Bump github actions & ship to correct tap dir

## 0.2.3 (2024-12-10)

### Fix

- :construction_worker: Pass correct token to GoReleaser Homebrew

## 0.2.2 (2024-12-10)

### Fix

- :construction_worker: Fix Goreleaser workflow

## 0.2.1 (2024-12-10)

### Fix

- :memo: Updating TODO and triggering first build

## 0.2.0 (2024-12-10)

## v0.54.1 (2027-01-01)

### Fix

- **web**: describe a postcard's back with a span, not a second img
- **web**: let screen readers and keyboards turn postcards over

## v0.54.0 (2026-11-23)

### Feat

- **fastfoto**: offer to quit the app holding the scanner

## v0.53.0 (2026-11-17)

### Feat

- **appcore**: stream atproto collection fetches into place

### Perf

- **collection**: index cached images by their stored hashes

## v0.52.0 (2026-11-17)

### Feat

- **appcore**: identify fetched cards by their postcard record's at-uri
- **appcore**: read atproto collections and follows for the app

## v0.51.0 (2026-11-17)

### Feat

- **atproto**: add the org.dotpostcard.follow lexicon

## v0.50.0 (2026-11-17)

### Feat

- **collection**: check and migrate a collection's schema explicitly

## v0.49.2 (2026-11-15)

### Fix

- **web**: rise only as far as the lift leaves to clear the page

## v0.49.1 (2026-11-15)

### Fix

- **web**: keep flip-none shadows from disk

## v0.49.0 (2026-11-15)

### Feat

- **web**: cast postcard shadows from a light

## v0.48.0 (2026-11-15)

### Feat

- **describe**: annotate transcriptions by style

## v0.47.0 (2026-11-15)

### Feat

- **collection**: write a new collection in place

## v0.46.0 (2026-11-14)

### Feat

- **atproto**: bound the lexicons' strings

### Fix

- **collection**: name size when write fails
- **collection**: reuse records by image

## v0.45.0 (2026-11-14)

### Feat

- **collection**: create, size and publish a collection in one command

## v0.44.0 (2026-11-14)

### Feat

- **cli**: turn a postcard's sides in place

## v0.43.0 (2026-11-14)

### Feat

- **fastfoto**: settle secret edges between lines of writing, clear of the card's edge
- **describe**: cover the whole address, even at the name's expense
- **describe**: date a card from its postmark when the sender didn't
- **describe**: read recipient, sender, date, place and address secrets from a card's message

## v0.42.0 (2026-11-14)

### Feat

- **collection**: publish a collection to atproto, and fetch one back
- **atproto**: upload a stored web-format postcard untouched
- **atproto**: add the org.dotpostcard.collection lexicon and generic record calls
- **fastfoto**: take a card's printed caption as its title, and keep it
- **collection**: store, show and search card titles
- give postcards an optional title

## v0.41.1 (2026-11-13)

### Fix

- **fastfoto**: cut out cards printed darker than the backing

## v0.41.0 (2026-11-13)

### Feat

- **fastfoto**: pause the scanner while too many postcards are still processing

### Perf

- **fastfoto**: hold less memory while postcards are processing

## v0.40.0 (2026-11-12)

### Feat

- **fastfoto**: report each card as scanned, then as ready

## v0.39.2 (2026-11-12)

### Fix

- write output files in one go so sync clients never see them half-made

## v0.39.1 (2026-11-12)

### Fix

- collect bare .postcard files from directories

## v0.39.0 (2026-11-12)

### BREAKING CHANGE

- `-A/--archival` is gone; use `--quality archive`.

### Feat

- replace --archival with --quality levels

## v0.38.2 (2026-11-12)

### Fix

- use install-steps DSL in fastfoto cask

## v0.38.1 (2026-11-12)

### Fix

- release the scanner cleanly on Ctrl-C

## v0.38.0 (2026-11-12)

### Feat

- name scanned cards from an LLM title
- print one block per card as it's scanned
- describe cards with postcards --llm too
- scan in memory, add -A and --top-side

### Refactor

- drop fastfoto-postcards --feed-scale

## v0.37.0 (2026-11-12)

### Feat

- only write components when -f asks for them

## v0.36.0 (2026-11-12)

### Feat

- convert each scanned card with fastfoto-postcards -f

### Fix

- stop USDZ encoding changing the options other formats use

## v0.35.0 (2026-11-12)

### Feat

- set skewed cards aside for a rescan
- list skewed cards to rescan after a run
- orient and describe cards with an LLM

### Fix

- let the scanner crop, so skewed cards keep their corners
- set cards aside once they lose 1.75 mm
- keep shadowed backing out of a card's outline
- take a card's outline from its lighter side

## v0.34.1 (2026-11-11)

### Fix

- show calendar backs upright in 3D
- render heteroriented web backs correctly

## v0.34.0 (2026-11-10)

### Feat

- scan postcards from a FastFoto FF-680W

## v0.33.1 (2026-11-09)

### Fix

- honour EXIF orientation in component images

## v0.33.0 (2026-09-28)

### Feat

- **atproto**: derive a record's key from its image blob's CID (#8)

## v0.32.0 (2026-09-27)

### Feat

- **postoffice**: accept the card's colour in the compile form (#7)

## v0.31.0 (2026-09-27)

### Feat

- **release**: attach the postoffice service worker wasm to each release (#6)

## v0.30.0 (2026-09-27)

### Feat

- **atproto**: split the PDS bundle codec out so records don't need the image toolchain (#5)

## v0.29.0 (2026-09-20)

### Feat

- reshape atproto postcard records to mirror the other formats

## v0.28.0 (2026-09-19)

### Feat

- upload to and download from an atproto PDS
- atproto record conversion and PDS client
- org.dotpostcard.postcard atproto lexicon

### Fix

- nil encode options no longer panic for lossless-capable web formats

## v0.27.0 (2026-08-11)

### Feat

- fail fast when postcard output files already exist

## v0.26.0 (2026-08-11)

### Feat

- full APP1 jpeg xmp injection

## v0.25.0 (2026-07-19)

### Feat

- generate component YAML sidecars from metadata JSON
- extract metadata JSON from card bytes and YAML sidecars
- compile postcards from raw scans via the appcore facade

## v0.24.0 (2026-07-12)

### Feat

- two-sided scans correct each other's borders
- guarantee full opacity inside the card
- soft alpha matting for border removal, preserving fibrous edges

### Fix

- border detection on low-contrast, flush-edge, and mismatched-resolution scans

## v0.23.0 (2026-07-11)

### Feat

- distinct-people listing for search autocomplete

## v0.22.0 (2026-07-11)

### Feat

- field-scoped search filters for the app

## v0.21.2 (2026-07-10)

### Fix

- scope the go 1.26 toolchain to the xcframework build

## v0.21.1 (2026-07-10)

### Fix

- build xcframework with the go 1.26.x toolchain

## v0.21.0 (2026-07-08)

### Feat

- **web**: add single-extension .postcard output variant

## v0.20.0 (2026-07-07)

### Feat

- xcframework version bump

## v0.19.2 (2026-07-06)

### Fix

- discard TinyGo's go.sum mutation before releasing

## v0.19.1 (2026-07-06)

### Fix

- use TinyGo 0.40.0 in release builds

## v0.19.0 (2026-07-05)

### Feat

- transient write operations in the app-core facade
- collection titles and transparency-preserving thumbnails
- add .postcard.db collection format, CLI, and app-core bindings

### Refactor

- adopt .postcards as the collection file extension

## v0.18.0 (2026-07-04)

### Feat

- alter usd material properties

## v0.17.3 (2026-02-19)

### Fix

- prevents panic when out-there dir doesn't exist

## v0.17.2 (2026-02-19)

### Fix

- go mod state

## v0.17.1 (2026-02-19)

### Fix

- iptc outline was incorrectly flipped

## v0.17.0 (2026-02-19)

### Feat

- add image outline to IPTC data for web format

### Fix

- no tap-flash on mobile safari

## v0.16.1 (2025-12-05)

### Fix

- correct the metadata guide

## v0.16.0 (2025-12-05)

### Feat

- add metadata JSON schema file

## v0.15.10 (2025-11-30)

### Fix

- bump go-libwebp to remove deps

## v0.15.9 (2025-11-25)

### Fix

- migrate to fixed go-libwebp v2.3.1

## v0.15.8 (2025-11-12)

### Fix

- bump libwebp version, fix webp quality

## v0.15.7 (2025-11-02)

### Fix

- increase quality of non-archival webp images

## v0.15.6 (2025-11-02)

### Refactor

- :arrow_up: bump dependencies

## v0.15.5 (2025-08-03)

### Fix

- expose the postcard css, so it can be grabbed programatically

## v0.15.4 (2025-07-27)

### Fix

- svg decoding

## v0.15.3 (2025-07-27)

### Fix

- bump TinyGo build version

## v0.15.2 (2025-07-27)

### Fix

- support macOS TIFF images

## v0.15.1 (2025-07-26)

### Fix

- allow one-sided postcards in usdz files

## v0.15.0 (2025-07-26)

### Feat

- polish for first pass of svg creator
- unpolished svg web format (no decode)

### Fix

- set v0.0.0 as version for tests, to prevent flip-flopping on release
- ensure card colour is used as the background colour for all JPEG images
- Keep metadata in JPEG

## v0.14.15 (2025-07-12)

### Fix

- go mod tidy

## v0.14.14 (2025-07-12)

### Fix

- allow creating non-lossless WebP images (#3)

## v0.14.13 (2025-07-11)

### Fix

- tidy go mod

## v0.14.12 (2025-07-11)

### Fix

- fix failing tests after card colour
- hacky detection of transparent postcards decoded from web versions
- fix: speed up secrets processing

## v0.14.11 (2025-04-11)

### Fix

- **postoffice**: :bug: Ensure USD only gets texture, not HTML/CSS

## v0.14.10 (2025-04-10)

### Fix

- **postoffice**: Attempt to fix webserver path issues

## v0.14.9 (2025-04-09)

### Fix

- Add CardColor into XMP data

## v0.14.8 (2025-04-09)

### Fix

- :heavy_minus_sign: Remove dependency on deprecated package

## v0.14.7 (2025-04-09)

### Fix

- Handle USDZ alignment paddings less than 4 bytes long

## v0.14.6 (2025-04-09)

### Fix

- Create fully valid USDZ
- Correctly offset USDZ file data

### Refactor

- Better error messages on localhost
- **postoffice**: Allow for other endpoints within wasm

## v0.14.5 (2025-04-06)

### Fix

- Switches the HTML and CSS "codecs" to be support files of the web output (which they are), so that they can be affected by the choices within it (eg. the image format being used).

## v0.14.4 (2025-04-06)

### Fix

- :recycle: Prevent panic when encode opts are nil

## v0.14.3 (2025-04-04)

### Fix

- **postoffice**: :lipstick: Remove HTML/CSS boxes for USD download

## v0.14.2 (2025-04-04)

### Fix

- Treat edges of image as transparent
- Support card colour and thickness in 3D models

## v0.14.1 (2025-04-04)

### Fix

- Fix dependencies

## v0.14.0 (2025-04-04)

### Feat

- :sparkles: 3D models that represent postcard transparency

### Refactor

- :fire: Remove old template format

## v0.13.2 (2025-03-08)

### Fix

- :construction_worker: Inject and retrieve countrycode from XMP

## v0.13.1 (2025-03-08)

### Fix

- :construction_worker: Fix go.mod

## v0.13.0 (2025-03-08)

### Feat

- Allow specifying the country as part of the location
- **postoffice**: Allow selection of secrets in PostOffice
- **postoffice**: Show front/back image when chosen
- **postoffice**: Add loading spinner while creating
- **postoffice**: Show only the appropriate flip choices
- **postoffice**: :art: Style the Postoffice
- **postoffice**: Allow noJS friendly web response
- :technologist: Add the postcards info command
- :lipstick: Add Underline annotation style
- :construction: Add web-based postcard maker, including WASM
- :construction: Support WASM as compilation target
- :children_crossing: Allow USDZ creation without OpenUSD
- :necktie: Allow XMP as component input
- Allow ignoring transparency

### Fix

- :technologist: Use v prefix for git tags
- Overwrite wasm_exec files if needed
- :green_heart: Update go.sum & README, to allow build to work
- :art: Fix lint issue with Github Action
- :green_heart: Copy correct wasm & service worker exec files
- :green_heart: Install TinyGo before build
- :green_heart: Install QTC binary before build
- :bug: Fix build bug, makes qtc available & generates after go mod
- **postoffice**: Show useful errors on failure
- **postoffice**: :bug: Detect & give reasonable error when input image too large
- **postoffice**: Simplify HTML output & fix flip none output
- **postoffice**: :bug: Allow decimals on lat/long input
- **postoffice**: Switch to local wasm_exec.js and sw.js
- **postoffice**: Fix .only-empty to only show without items
- Update TODO.md
- Move experimental marker to the right
- Move Checkboxes to the right side
- **postoffice**: Stop loading after downloading a file
- **postoffice**: Hide output when restarting form
- Use Upload Pages Artifact action
- Deploy static postoffice to Github Pages
- **postoffice**: :bug: Forgot to merge extra git chunk
- :bug: Prevent segfault extracting empty lat/long from XMP
- Swap back to WebP as default transparent/lossless format for web
- :bug: Fix WebP XMP padding byte issue
- :bug: Correct the CRC32 calculated for the iTXt PNG chunk
- Prevent segfault when no SentOn date
- Handle finding -only images as part of a component bundle
- Prevent empty fields from appearing in YAML
- :poop: Custom image decoder selection
- Prevent flip for single-sided cards
- :bug: Set the *right* HTML codes for annotations
- Correct HTML output for underline Annotation
- :bug: Correctly half the web decoder's FrontSize.PxHeight
- :bug: Correct TIDD width/height ordering on EXIF read
- **border-detector**: :bug: Fix incorrect scaling threshold value
- Align chunks with even offsets
- Improve transparency algorithm
- Allow ignoring transparency and removing border
- Work around Goreleaser brew.ids issue
- Allow different binary counts
- Ensure binaries have the same count
- Remove unneeded rm command in build
- :construction_worker: Ensure the build can complete, even with WASM in the www/postoffice dir
- Update TODO & force a build
- 👷‍♂️ Correct order of builds in Github Actions
- 👷‍♂️ Fix "Unknown flag --id"
- :construction_worker: Don;t push service worker to homebrew
- Add inputs for all postcard metadata
- :white_check_mark: Add YAML tests and fix discovered issue
- :adhesive_bandage: Collect the physical & pixel size from XMP
- :construction_worker: Bump github actions & ship to correct tap dir
- :construction_worker: Pass correct token to GoReleaser Homebrew
- :construction_worker: Fix Goreleaser workflow
- :memo: Updating TODO and triggering first build

### Refactor

- :zap: Swap templating library & compile WASM with TinyGo
- :art: Break border removal into own file

### Perf

- :arrow_up: Bump versions
- :arrow_up: Upgrade dependencies
