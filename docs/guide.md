# `sbomgr` Hands-On Guide

A practical guide to using `sbomgr` with real examples. Run these commands from the repo root.

---

## What is `sbomgr`?

`sbomgr` (SBOM Grep) is a command-line tool for searching through **Software Bill of Materials (SBOM)** files. It is format-agnostic and supports both **SPDX** and **CycloneDX** in JSON, XML, YAML, RDF, and tag-value formats.

### Why `sbomgr`?

Modern software ships with dozens, hundreds, or even thousands of dependencies. SBOMs capture this dependency graph, but they are often large, dense JSON/XML files that are hard to query by hand. `sbomgr` lets you:

- **Find packages by name, PURL, CPE, or checksum**: across single files or entire directories
- **Filter by SBOM format**: search only SPDX or only CycloneDX files
- **Output results as tables, JSON Lines, or custom columns**: for human reading or machine pipelines
- **Run CI checks**: quietly verify if a package (or a known-bad dependency) exists in your SBOMs

Think of it as `grep` for SBOMs.

---

## Table of Contents

- [`sbomgr` Hands-On Guide](#sbomgr-hands-on-guide)
  - [What is `sbomgr`?](#what-is-sbomgr)
    - [Why `sbomgr`?](#why-sbomgr)
  - [Table of Contents](#table-of-contents)
  - [1. Build \& Basic Usage](#1-build--basic-usage)
  - [2. The `packages` Command](#2-the-packages-command)
    - [1. Search by Name](#1-search-by-name)
      - [Exact Match](#exact-match)
      - [Regex Match](#regex-match)
      - [Case-Insensitive Match](#case-insensitive-match)
    - [2. Search by PURL](#2-search-by-purl)
      - [Exact Match (Often Fails)](#exact-match-often-fails)
      - [Regex Match](#regex-match-1)
      - [Case-Insensitive Match](#case-insensitive-match-1)
    - [3. Search by Checksum](#3-search-by-checksum)
      - [Exact Match](#exact-match-1)
      - [Regex Match](#regex-match-2)
      - [Case-Insensitive Match](#case-insensitive-match-2)
  - [3. Output Options](#3-output-options)
    - [Count Matches](#count-matches)
    - [JSON Lines Output](#json-lines-output)
    - [Custom Output Format](#custom-output-format)
    - [Include Licenses](#include-licenses)
    - [Filter by Spec (SPDX vs CDX)](#filter-by-spec-spdx-vs-cdx)
    - [Recursive Directory Search](#recursive-directory-search)
  - [Quick Reference: Flag Combinations](#quick-reference-flag-combinations)

## 1. Build & Basic Usage

```sh
# Clone the repository and Build the binary
make build

# Run it directly from the build directory
./build/sbomgr version

# Or install to your GOPATH/bin so it's available as 'sbomgr' everywhere
make install
sbomgr version
```

## 2. The `packages` Command

`packages` is the primary (and currently only) search command in `sbomgr`, which is used for searching packages/component across SBOM files by matching component metadata such as name, PURL, CPE, or checksum. And the `package` command accepts exactly **one argument**: a file or directory path.

Now, let's look up at the various examples searching packages using different metadata of components.

### 1. Search by Name

Let's search a package via **name**, where flag `-N` represents `name`.

#### Exact Match

Find a package whose name exactly matches the given string.

```sh
sbomgr packages -N 'github.com/kyverno/kyverno' samples/complete-sbom.cdx.json
```

```sh
sbomgr packages -N 'github.com/kyverno/kyverno' samples/complete-sbom.spdx.json
```

```sh
sbomgr packages -N 'github.com/kyverno/kyverno' samples/
```

**Output:**

```sh
samples/complete-sbom.cdx.json    github.com/kyverno/kyverno    v1.14.0    github.com/kyverno/kyverno    v1.14.0
```

#### Regex Match

Find packages whose name contains a given pattern using regex. The `-E` flag treats the pattern as a regular expression (RE2 syntax), so you don't need the exact full name — any substring works.

Find packages whose name contains "kyverno" OR "rekor":

```sh
sbomgr packages -EN 'kyverno|rekor' samples/complete-sbom.cdx.json
```

Find packages whose name starts with "github.com/Masterminds":

```sh
sbomgr packages -EN '^github\.com/Masterminds' samples/trivy-bom.cdx.json
```

#### Case-Insensitive Match

Find packages without worrying about uppercase or lowercase letters. The `-i` flag enables case-insensitive matching. **Important:** This only works well with `-E` (regex).

Find a package whose name contains "KYVERNO" (matches "kyverno" anywhere in the name):

```sh
sbomgr packages -iEN 'KYVERNO' samples/complete-sbom.cdx.json
```

Find a package whose name contains "KYveRNO" (still matches "kyverno"):

```sh
sbomgr packages -iEN 'KYveRNO' samples/complete-sbom.cdx.json
```

The following does NOT work because `-i` without `-E` does exact full-string match, and "KYVERNO" is not the full package name:

```sh
sbomgr packages -iN 'KYVERNO' samples/complete-sbom.cdx.json
```

**Tip:** `-iE` (or `-iEN`) is the combo you want for flexible, case-insensitive searching.

### 2. Search by PURL

Now let's search using **PURL** (Package URL), where flag `-P` represents `purl`.

#### Exact Match (Often Fails)

Find a package with PURL `pkg:golang/github.com/kyverno/kyverno@v1.14.0`. This exact match often fails because PURLs include extra qualifiers like `?type=module&goos=linux`:

```sh
sbomgr packages -P 'pkg:golang/github.com/kyverno/kyverno@v1.14.0' samples/complete-sbom.cdx.json
```

#### Regex Match

Find a package whose PURL contains "kyverno" with version "v1.14" anywhere in the PURL. The `-E` flag is essential here since exact PURL matching rarely works:

```sh
sbomgr packages -EP 'kyverno.*v1\.14' samples/complete-sbom.spdx.json
```

#### Case-Insensitive Match

Find a package whose PURL contains "KYVERNO" (case-insensitive):

```sh
sbomgr packages -iEP 'KYVERNO' samples/complete-sbom.spdx.json
```

### 3. Search by Checksum

Let's search using **checksum** (SHA-256, etc.), where flag `-H` represents `checksum`.

#### Exact Match

Find a package with an exact SHA-256 checksum. First, look up a checksum value from the SPDX file:

```sh
jq '.packages[].checksums[0].checksumValue' samples/complete-sbom.spdx.json | head -1
```

Then search for the package with that checksum:

```sh
sbomgr packages -H '89fb71dddbb3389dd3018c7f63dd6350b1611f382613c5c31edfee67006ac28e' samples/complete-sbom.spdx.json
```

#### Regex Match

Find a package whose checksum starts with a specific hex prefix:

```sh
sbomgr packages -EH '^89fb71dd' samples/complete-sbom.spdx.json
```

#### Case-Insensitive Match

Find a package whose checksum contains "89FB71DD" (case-insensitive). While checksums are typically lowercase, this demonstrates the pattern:

```sh
sbomgr packages -iEH '89FB71DD' samples/complete-sbom.spdx.json
```

## 3. Output Options

### Count Matches

Suppress normal output and print counts.

Count total packages in a single SBOM file (suppresses normal output):

```sh
sbomgr packages -c samples/complete-sbom.cdx.json
```

Same count, but output as JSON for machine parsing:

```sh
sbomgr packages -jc samples/complete-sbom.cdx.json | jq .
```

### JSON Lines Output

Output results as JSON Lines for piping to tools like `jq`.

JSON output WITHOUT `-O`: packages appear as empty `{}` (known issue):

```sh
sbomgr packages -j -N 'github.com/kyverno/kyverno' samples/complete-sbom.cdx.json | jq .
```

JSON output WITH `-O`: include package name, version, and PURL fields:

```sh
sbomgr packages -j -O 'pkgn,pkgv,purl' -N 'github.com/kyverno/kyverno' samples/complete-sbom.cdx.json | jq .
```

### Custom Output Format

Use `-O` with a comma-separated list of field codes to control what columns appear.

| Code | Meaning |
|------|---------|
| `filen` | File path |
| `tooln` | Tool name (first only) |
| `toolv` | Tool version |
| `docn` | SBOM document name |
| `docv` | SBOM document version |
| `cpe` | CPE (first only) |
| `purl` | PURL |
| `pkgn` | Package name |
| `pkgv` | Package version |
| `pkgl` | Package licenses |
| `specn` | Spec name (spdx / cdx) |
| `chkn` | Checksum algorithm |
| `chkv` | Checksum value |
| `repo` | Repository URL |
| `direct` | Direct dependency flag |

Show file path, tool info, and package name/version/PURL:

```sh
sbomgr packages -O 'filen,tooln,toolv,pkgn,pkgv,purl' -N 'github.com/kyverno/kyverno' samples/complete-sbom.cdx.json
```

Show file path, package details, checksums, and dependency type:

```sh
sbomgr packages -O 'filen,pkgn,pkgv,chkn,chkv,direct' samples/trivy-bom.cdx.json
```

### Include Licenses

Append license information to the output with `-l`.

Search for "kyverno" and include the package's license in the output:

```sh
sbomgr packages -l -N 'github.com/kyverno/kyverno' samples/complete-sbom.cdx.json
```

### Filter by Spec (SPDX vs CDX)

Limit searches to only SPDX or only CycloneDX files.

Count packages in SPDX-format SBOMs only:

```sh
sbomgr packages -c --spdx samples/
```

Count packages in CycloneDX-format SBOMs only:

```sh
sbomgr packages -c --cdx samples/
```

Note: `--spdx` and `--cdx` are mutually exclusive (cannot use both together).

**Note:** SPDX 3.0 files are **not yet supported** (see Issue #1). Files with `@context` / `@graph` JSON-LD format will be silently skipped.

---

### Recursive Directory Search

Use `-r` to search all subdirectories.

Recursively count all packages across all SBOM files in `samples/` and subdirectories:

```sh
sbomgr packages -c -r samples/
```

## Quick Reference: Flag Combinations

| Goal | Command |
|------|---------|
| Find exact name | `sbomgr packages -N 'name' file` |
| Find by regex | `sbomgr packages -EN 'regex' file` |
| Find case-insensitively | `sbomgr packages -iEN 'regex' file` |
| Count all packages | `sbomgr packages -c file` |
| JSON output | `sbomgr packages -j -O 'pkgn,pkgv' file` |
| CI check | `sbomgr packages -qN 'name' file` |
| Custom columns | `sbomgr packages -O 'filen,pkgn,pkgv' file` |
| Recursive | `sbomgr packages -cr dir/` |
| SPDX only | `sbomgr packages --spdx dir/` |
| CDX only | `sbomgr packages --cdx dir/` |
| With licenses | `sbomgr packages -l -N 'name' file` |
