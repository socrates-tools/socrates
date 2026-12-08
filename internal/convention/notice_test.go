package convention

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	"github.com/socrates-tools/socrates/agora/assets"
	designskill "github.com/socrates-tools/socrates/design/skill"
	"github.com/socrates-tools/socrates/internal/testing/source"
)

func TestAnEmbeddedAssetWithNoEntryFailsTheCheck(t *testing.T) {
	embedded := fstest.MapFS{
		"bundle/surface.js":                   &fstest.MapFile{Data: []byte("(()=>{})();")},
		"bundle/fonts/IBMPlexSerif-400.woff2": &fstest.MapFile{Data: []byte("a face somebody bundled")},
	}
	notice := "bundle/surface.js is the client, and it is socrates' own work.\n"

	unaccounted, err := EmbeddedFilesWithoutANotice(embedded, notice)
	if err != nil {
		t.Fatalf("reading what is embedded: %v", err)
	}

	want := []string{"bundle/fonts/IBMPlexSerif-400.woff2"}
	if diff := cmp.Diff(want, unaccounted); diff != "" {
		t.Errorf("the unaccounted files differ (-want +got):\n%s", diff)
	}
}

const aNoticeNamingALibraryOfEachShippedFile = "==========================\n" +
	"lit 3.3.3\n" +
	"Bundled into bundle/surface.js.\n" +
	"==========================\n\n" +
	"Copyright (c) 2017 Google LLC. All rights reserved.\n\n" +
	"==========================\n" +
	"tailwindcss 4.3.3\n" +
	"Bundled into bundle/surface.css.\n" +
	"==========================\n\n" +
	"Copyright (c) Tailwind Labs, Inc.\n"

func theBundle(js, css string) fstest.MapFS {
	return fstest.MapFS{
		"surface.js":  &fstest.MapFile{Data: []byte(js)},
		"surface.css": &fstest.MapFile{Data: []byte(css)},
	}
}

func TestABundlerThatDeletesNoticesFailsTheSuite(t *testing.T) {
	bundled := []string{"lit", "tailwindcss"}

	carried := theBundle("(()=>{})();\n/*! Copyright (c) 2017 Google LLC. All rights reserved. */\n", "/*! Copyright (c) Tailwind Labs, Inc. */\n.a{}\n")
	if missing := NoticesTheBundleDoesNotCarry(carried, aNoticeNamingALibraryOfEachShippedFile, bundled); len(missing) != 0 {
		t.Errorf("the check reported %v against a bundle that carries each notice", missing)
	}

	deleted := theBundle("(()=>{})();\n", ".a{}\n")
	want := []MissingNotice{
		{Library: "lit", File: "surface.js", Line: "Copyright (c) 2017 Google LLC. All rights reserved."},
		{Library: "tailwindcss", File: "surface.css", Line: "Copyright (c) Tailwind Labs, Inc."},
	}
	if diff := cmp.Diff(want, NoticesTheBundleDoesNotCarry(deleted, aNoticeNamingALibraryOfEachShippedFile, bundled)); diff != "" {
		t.Errorf("what the bundle does not carry differs (-want +got):\n%s", diff)
	}
}

func TestANoticeCarriedByTheWrongShippedFileDoesNotCountForTheFileTheLibraryShipsIn(t *testing.T) {
	bundled := []string{"lit", "tailwindcss"}

	swapped := theBundle("(()=>{})();\n/*! Copyright (c) Tailwind Labs, Inc. */\n", "/*! Copyright (c) 2017 Google LLC. All rights reserved. */\n.a{}\n")
	want := []MissingNotice{
		{Library: "lit", File: "surface.js", Line: "Copyright (c) 2017 Google LLC. All rights reserved."},
		{Library: "tailwindcss", File: "surface.css", Line: "Copyright (c) Tailwind Labs, Inc."},
	}
	if diff := cmp.Diff(want, NoticesTheBundleDoesNotCarry(swapped, aNoticeNamingALibraryOfEachShippedFile, bundled)); diff != "" {
		t.Errorf("what the bundle does not carry differs (-want +got):\n%s", diff)
	}
}

func TestALibraryWhoseNoticeNamesNoShippedFileFailsTheCheck(t *testing.T) {
	notice := "==========================\n" +
		"lit 3.3.3\n" +
		"BSD 3-Clause License.\n" +
		"==========================\n\n" +
		"Copyright (c) 2017 Google LLC. All rights reserved.\n"

	want := []MissingNotice{{Library: "lit", Line: "Copyright (c) 2017 Google LLC. All rights reserved."}}
	if diff := cmp.Diff(want, NoticesTheBundleDoesNotCarry(theBundle("", ""), notice, []string{"lit"})); diff != "" {
		t.Errorf("what the bundle does not carry differs (-want +got):\n%s", diff)
	}
}

func TestALibraryTheNoticeStatesNoCopyrightLineForFailsTheCheck(t *testing.T) {
	want := []MissingNotice{{Library: "left-pad"}}
	if diff := cmp.Diff(want, NoticesTheBundleDoesNotCarry(theBundle("", ""), aNoticeNamingALibraryOfEachShippedFile, []string{"left-pad"})); diff != "" {
		t.Errorf("what the bundle does not carry differs (-want +got):\n%s", diff)
	}
}

func TestAnAssetInTheSourceButNotInTheBinaryNeedsNoEntry(t *testing.T) {
	tree := t.TempDir()
	write(t, tree, filepath.Join("web", "fonts", "IBMPlexSerif-400.woff2"), "a face nobody bundled")

	embedded := fstest.MapFS{
		"bundle/surface.js": &fstest.MapFile{Data: []byte("(()=>{})();")},
	}
	notice := "bundle/surface.js is the client, and it is socrates' own work.\n"

	unaccounted, err := EmbeddedFilesWithoutANotice(embedded, notice)
	if err != nil {
		t.Fatalf("reading what is embedded: %v", err)
	}

	if len(unaccounted) != 0 {
		t.Errorf("the check asked for an entry for %v, and what a binary distributes is what a notice is a condition of", unaccounted)
	}
}

const aNoticeNamingTwoModules = "==========================\n" +
	"golang.org/x/sync v0.21.0\n" +
	"Linked into cmd/socrates.\n" +
	"==========================\n\n" +
	"Copyright 2009 The Go Authors.\n\n" +
	"==========================\n" +
	"github.com/spf13/cobra v1.10.2\n" +
	"Linked into cmd/socrates.\n" +
	"==========================\n\n" +
	"Copyright 2013 Steve Francia\n"

func TestAModuleTheBinaryLinksAndTheNoticeDoesNotNameFailsTheCheck(t *testing.T) {
	linked := []string{"github.com/spf13/cobra", "golang.org/x/net", "golang.org/x/sync"}

	want := []string{"golang.org/x/net"}
	if diff := cmp.Diff(want, ModulesWithoutANotice(linked, aNoticeNamingTwoModules)); diff != "" {
		t.Errorf("the modules without an entry differ (-want +got):\n%s", diff)
	}
}

func TestAModuleWhosePathOnlyPrefixesANamedOneIsNotNamed(t *testing.T) {
	linked := []string{"github.com/spf13/cob"}

	want := []string{"github.com/spf13/cob"}
	if diff := cmp.Diff(want, ModulesWithoutANotice(linked, aNoticeNamingTwoModules)); diff != "" {
		t.Errorf("the modules without an entry differ (-want +got):\n%s", diff)
	}
}

func TestEveryLinkedModuleNamedInTheNoticeLeavesTheCheckQuiet(t *testing.T) {
	linked := []string{"github.com/spf13/cobra", "golang.org/x/sync"}

	if missing := ModulesWithoutANotice(linked, aNoticeNamingTwoModules); len(missing) != 0 {
		t.Errorf("the check reported %v against a notice naming every linked module", missing)
	}
	if stale := ModulesNoticedButNotLinked(linked, aNoticeNamingTwoModules); len(stale) != 0 {
		t.Errorf("the check reported %v against a notice naming only linked modules", stale)
	}
}

func TestAModuleTheNoticeNamesAndTheBinaryNoLongerLinksFailsTheCheck(t *testing.T) {
	linked := []string{"golang.org/x/sync"}

	want := []string{"github.com/spf13/cobra"}
	if diff := cmp.Diff(want, ModulesNoticedButNotLinked(linked, aNoticeNamingTwoModules)); diff != "" {
		t.Errorf("the modules noticed and not linked differ (-want +got):\n%s", diff)
	}
}

func TestAModuleNoticedAtAVersionOtherThanTheLinkedOneFailsTheCheck(t *testing.T) {
	linked := map[string]string{
		"github.com/spf13/cobra": "v1.10.2",
		"golang.org/x/sync":      "v0.22.0",
	}

	want := []VersionDisagreement{{Module: "golang.org/x/sync", Linked: "v0.22.0", Noticed: "v0.21.0"}}
	if diff := cmp.Diff(want, ModulesNoticedAtAnotherVersion(linked, aNoticeNamingTwoModules)); diff != "" {
		t.Errorf("the modules noticed at another version differ (-want +got):\n%s", diff)
	}
}

func TestEveryModuleNoticedAtTheLinkedVersionLeavesTheVersionCheckQuiet(t *testing.T) {
	linked := map[string]string{
		"github.com/spf13/cobra": "v1.10.2",
		"golang.org/x/sync":      "v0.21.0",
	}

	if disagreeing := ModulesNoticedAtAnotherVersion(linked, aNoticeNamingTwoModules); len(disagreeing) != 0 {
		t.Errorf("the check reported %v against a notice naming every module at the version linked", disagreeing)
	}
}

func TestAModuleNobodyNoticesIsLeftToTheCheckForMissingEntries(t *testing.T) {
	linked := map[string]string{"golang.org/x/net": "v0.61.0"}

	if disagreeing := ModulesNoticedAtAnotherVersion(linked, aNoticeNamingTwoModules); len(disagreeing) != 0 {
		t.Errorf("the version check reported %v for a module the notice does not name", disagreeing)
	}
}

const aLicenceTheModuleCarries = "Copyright 2009 The Go Authors.\n\nRedistribution and use in source and binary forms.\n"

const aPatentGrantTheModuleCarries = "Additional IP Rights Grant (Patents)\n\nGoogle hereby grants to You a licence.\n"

func aNoticeCarrying(licence string) string {
	return "==========================\n" +
		"golang.org/x/sync v0.22.0\n" +
		"Linked into cmd/socrates.\n" +
		"==========================\n\n" +
		licence + "\n" +
		"==========================\n" +
		"github.com/spf13/cobra v1.10.2\n" +
		"Linked into cmd/socrates.\n" +
		"==========================\n\n" +
		"Copyright 2013 Steve Francia\n"
}

func aModuleDirectoryHolding(t *testing.T, files map[string]string) string {
	t.Helper()

	directory := t.TempDir()
	for name, content := range files {
		write(t, directory, name, content)
	}
	return directory
}

func TestALicenceTextTheModuleCarriesAndTheNoticeDoesNotFailsTheCheck(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{"LICENSE": "Copyright 2009 The Go Authors.\n\nA clause the notice dropped.\n"})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}

	want := []LicenceDisagreement{{Module: "golang.org/x/sync", File: "LICENSE"}}
	if diff := cmp.Diff(want, disagreeing); diff != "" {
		t.Errorf("the licences the notice does not carry differ (-want +got):\n%s", diff)
	}
}

func TestEveryLicenceFileTheModuleCarriesIsCarriedByTheNotice(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{
		"LICENSE": aLicenceTheModuleCarries,
		"PATENTS": aPatentGrantTheModuleCarries,
	})
	carried := aNoticeCarrying(aLicenceTheModuleCarries + "\n" + aPatentGrantTheModuleCarries)

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, carried)
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}
	if len(disagreeing) != 0 {
		t.Errorf("the check reported %v against a notice carrying every licence file", disagreeing)
	}
}

func TestAPatentGrantTheNoticeDropsFailsTheCheck(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{
		"LICENSE": aLicenceTheModuleCarries,
		"PATENTS": aPatentGrantTheModuleCarries,
	})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}

	want := []LicenceDisagreement{{Module: "golang.org/x/sync", File: "PATENTS"}}
	if diff := cmp.Diff(want, disagreeing); diff != "" {
		t.Errorf("the licences the notice does not carry differ (-want +got):\n%s", diff)
	}
}

func TestALicenceCheckedAgainstAnotherModulesEntryFailsTheCheck(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{"LICENSE": "Copyright 2013 Steve Francia\n"})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}

	want := []LicenceDisagreement{{Module: "golang.org/x/sync", File: "LICENSE"}}
	if diff := cmp.Diff(want, disagreeing); diff != "" {
		t.Errorf("the licences the notice does not carry differ (-want +got):\n%s", diff)
	}
}

func TestALicenceStatedWithWindowsLineEndingsIsTheSameLicence(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{"LICENSE": strings.ReplaceAll(aLicenceTheModuleCarries, "\n", "\r\n")})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}
	if len(disagreeing) != 0 {
		t.Errorf("the check reported %v against the same text with other line endings", disagreeing)
	}
}

func TestAModuleHoldingNoLicenceFileFailsTheCheckRatherThanPassing(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{"README.md": "no licence here"})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/sync": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}

	want := []LicenceDisagreement{{Module: "golang.org/x/sync"}}
	if diff := cmp.Diff(want, disagreeing); diff != "" {
		t.Errorf("the licences the notice does not carry differ (-want +got):\n%s", diff)
	}
}

func TestAModuleTheNoticeDoesNotNameIsLeftToTheCheckForMissingEntries(t *testing.T) {
	directory := aModuleDirectoryHolding(t, map[string]string{"LICENSE": aLicenceTheModuleCarries})

	disagreeing, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(map[string]string{"golang.org/x/net": directory}, aNoticeCarrying(aLicenceTheModuleCarries))
	if err != nil {
		t.Fatalf("reading the licence files: %v", err)
	}
	if len(disagreeing) != 0 {
		t.Errorf("the licence check reported %v for a module the notice does not name", disagreeing)
	}
}

func TestAWorkspacePackageTheClientDependsOnIsNotALibraryItBundlesFromElsewhere(t *testing.T) {
	tree := t.TempDir()
	write(t, tree, filepath.Join(ClientPackages, "surface", "package.json"), `{
  "name": "@agora/surface",
  "dependencies": {
    "@agora/ui": "workspace:*"
  }
}
`)
	write(t, tree, filepath.Join(ClientPackages, "ui", "package.json"), `{
  "name": "@agora/ui",
  "dependencies": {
    "highlight.js": "^11.11.1"
  }
}
`)

	bundled, err := LibrariesTheClientBundles(tree)
	if err != nil {
		t.Fatalf("reading what the client bundles: %v", err)
	}

	if diff := cmp.Diff([]string{"highlight.js"}, bundled); diff != "" {
		t.Errorf("the libraries the client bundles differ (-want +got):\n%s", diff)
	}
}

func TestALibraryAddedToAnyWorkspacePackageIsOneTheClientBundles(t *testing.T) {
	tree := t.TempDir()
	write(t, tree, filepath.Join(ClientPackages, "surface", "package.json"), `{
  "name": "@agora/surface",
  "dependencies": {
    "@agora/ui": "workspace:*",
    "a-fabricated-library": "^1.0.0"
  }
}
`)
	write(t, tree, filepath.Join(ClientPackages, "ui", "package.json"), `{
  "name": "@agora/ui",
  "dependencies": {
    "highlight.js": "^11.11.1"
  }
}
`)

	bundled, err := LibrariesTheClientBundles(tree)
	if err != nil {
		t.Fatalf("reading what the client bundles: %v", err)
	}

	if diff := cmp.Diff([]string{"a-fabricated-library", "highlight.js"}, bundled); diff != "" {
		t.Errorf("the libraries the client bundles differ (-want +got):\n%s", diff)
	}
}

const aNoticeNamingTheLandingStylesheet = "==========================\n" +
	"tailwindcss 4.3.3\n" +
	"Bundled into bundle/surface.css and site/site.generated.css.\n" +
	"==========================\n\n" +
	"Copyright (c) Tailwind Labs, Inc.\n"

func theLandingPage(css string) fstest.MapFS {
	return fstest.MapFS{
		"index.html":         &fstest.MapFile{Data: []byte("<!doctype html>")},
		"site.generated.css": &fstest.MapFile{Data: []byte(css)},
	}
}

func TestALandingStylesheetThatDropsTailwindsNoticeFailsTheSuite(t *testing.T) {
	bundled := []string{"tailwindcss"}

	carried := theLandingPage("/*! Copyright (c) Tailwind Labs, Inc. */\n.a{}\n")
	if missing := NoticesTheLandingPageDoesNotCarry(carried, aNoticeNamingTheLandingStylesheet, bundled); len(missing) != 0 {
		t.Errorf("the check reported %v against a landing stylesheet that carries the notice", missing)
	}

	dropped := theLandingPage(".a{}\n")
	want := []MissingNotice{{Library: "tailwindcss", File: "site.generated.css", Line: "Copyright (c) Tailwind Labs, Inc."}}
	if diff := cmp.Diff(want, NoticesTheLandingPageDoesNotCarry(dropped, aNoticeNamingTheLandingStylesheet, bundled)); diff != "" {
		t.Errorf("what the landing stylesheet does not carry differs (-want +got):\n%s", diff)
	}
}

func TestALandingStylesheetNoNoticeNamesFailsTheSuite(t *testing.T) {
	notice := "==========================\n" +
		"tailwindcss 4.3.3\n" +
		"Bundled into bundle/surface.css.\n" +
		"==========================\n\n" +
		"Copyright (c) Tailwind Labs, Inc.\n"

	carried := theLandingPage("/*! Copyright (c) Tailwind Labs, Inc. */\n.a{}\n")
	want := []MissingNotice{{File: "site.generated.css"}}
	if diff := cmp.Diff(want, NoticesTheLandingPageDoesNotCarry(carried, notice, []string{"tailwindcss"})); diff != "" {
		t.Errorf("what the notice leaves unnamed differs (-want +got):\n%s", diff)
	}
}

func openFontLicence(copyright string) []string {
	return []string{
		copyright,
		"SIL Open Font License, Version 1.1",
		"SIL OPEN FONT LICENSE Version 1.1",
		`THE FONT SOFTWARE IS PROVIDED "AS IS"`,
		"PERMISSION & CONDITIONS",
	}
}

var licenceOfAFontFamily = map[string][]string{
	"Cinzel":         openFontLicence("Copyright 2020 The Cinzel Project Authors (https://github.com/NDISCOVER/Cinzel)"),
	"Manrope":        openFontLicence("Copyright 2019 The Manrope Project Authors (https://github.com/sharanda/manrope)"),
	"JetBrains Mono": openFontLicence("Copyright 2020 The JetBrains Mono Project Authors (https://github.com/JetBrains/JetBrainsMono)"),
}

var licenceOfABundledLibrary = map[string][]string{
	"lit": {
		"BSD 3-Clause License",
		"Copyright (c) 2017 Google LLC. All rights reserved.",
		"Redistribution and use in source and binary forms, with or without",
		`THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"`,
	},
	"tailwindcss": {
		"MIT License",
		"Copyright (c) Tailwind Labs, Inc.",
		"Permission is hereby granted, free of charge, to any person obtaining a copy",
		`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND`,
	},
	"marked": {
		"MIT License",
		"Copyright (c) 2018+, MarkedJS (https://github.com/markedjs/)",
		"Copyright (c) 2011-2018, Christopher Jeffrey (https://github.com/chjj/)",
		"Permission is hereby granted, free of charge, to any person obtaining a copy",
		`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND`,
		"Copyright © 2004, John Gruber",
		"Redistribution and use in source and binary forms, with or without",
		`This software is provided by the copyright holders and contributors "as is"`,
	},
	"highlight.js": {
		"BSD 3-Clause License",
		"Copyright (c) 2006, Ivan Sagalaev.",
		"Redistribution and use in source and binary forms, with or without",
		`THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"`,
	},
}

var declaredFamily = regexp.MustCompile(`@font-face\s*\{[^}]*font-family\s*:\s*['"]?([^;'"}]+)`)

func TestAnEmbeddedFontsLicenceTravelsWithTheWork(t *testing.T) {
	notice := rootDocument(t, NoticeFile)

	faces, err := fs.Glob(assets.Files(), filepath.ToSlash(filepath.Join("fonts", "*.woff2")))
	if err != nil {
		t.Fatalf("reading what the bundle embeds: %v", err)
	}
	if len(faces) == 0 {
		t.Fatalf("the bundle embeds no font face, so this test proves nothing")
	}

	for _, face := range faces {
		if !strings.Contains(notice, filepath.Base(face)) {
			t.Errorf("%s names no %s, and that face ships inside the binary", NoticeFile, filepath.Base(face))
		}
	}

	for _, family := range familiesTheStylesheetDeclares(t) {
		if !strings.Contains(notice, family) {
			t.Errorf("%s names no %q, and the embedded stylesheet asks for it", NoticeFile, family)
		}

		clauses, stated := licenceOfAFontFamily[family]
		if !stated {
			t.Errorf("%q is embedded and this test states no licence text for it: state it here and carry it in %s", family, NoticeFile)
			continue
		}
		for _, clause := range clauses {
			if !strings.Contains(notice, clause) {
				t.Errorf("%s carries no %q, so the licence of %q is referred to rather than carried", NoticeFile, clause, family)
			}
		}
	}
}

func TestAnEmbeddedLibrarysLicenceTravelsWithTheWork(t *testing.T) {
	notice := rootDocument(t, NoticeFile)

	for _, library := range librariesTheClientBundles(t) {
		if !strings.Contains(notice, library) {
			t.Errorf("%s names no %s, and it is bundled into the client that ships", NoticeFile, library)
		}

		clauses, stated := licenceOfABundledLibrary[library]
		if !stated {
			t.Errorf("%s is bundled and this test states no licence text for it: state it here and carry it in %s", library, NoticeFile)
			continue
		}
		for _, clause := range clauses {
			if !strings.Contains(notice, clause) {
				t.Errorf("%s carries no %q, so the licence of %s is referred to rather than carried", NoticeFile, clause, library)
			}
		}
	}
}

func familiesTheStylesheetDeclares(t *testing.T) []string {
	t.Helper()

	held, err := fs.ReadFile(assets.Files(), "surface.css")
	if err != nil {
		t.Fatalf("reading the embedded stylesheet: %v", err)
	}

	var declared []string
	for _, face := range declaredFamily.FindAllStringSubmatch(string(held), -1) {
		family := strings.TrimSpace(face[1])
		if !slices.Contains(declared, family) {
			declared = append(declared, family)
		}
	}
	slices.Sort(declared)

	if len(declared) == 0 {
		t.Fatalf("the embedded stylesheet declares no font family, so this test proves nothing")
	}
	return declared
}

func librariesTheClientBundles(t *testing.T) []string {
	t.Helper()

	bundled, err := LibrariesTheClientBundles(source.Root(t))
	if err != nil {
		t.Fatalf("reading what the client bundles: %v", err)
	}
	if len(bundled) == 0 {
		t.Fatalf("the client bundles nothing, so this test proves nothing")
	}
	return bundled
}

func TestEveryModuleTheBinaryLinksIsNamedInTheNoticeAtTheVersionLinkedAndNoOtherIs(t *testing.T) {
	notice := rootDocument(t, NoticeFile)

	linked := source.LinkedModules(t, "./cmd/socrates")
	if len(linked) == 0 {
		t.Fatalf("the binary links no module, so this test proves nothing")
	}

	paths := make([]string, 0, len(linked))
	versions := make(map[string]string, len(linked))
	for _, module := range linked {
		paths = append(paths, module.Path)
		versions[module.Path] = module.Version
	}

	for _, module := range ModulesWithoutANotice(paths, notice) {
		t.Errorf("%s names no %s, and the binary links it in", NoticeFile, module)
	}
	for _, module := range ModulesNoticedButNotLinked(paths, notice) {
		t.Errorf("%s names %s as linked into the binary, and it is not", NoticeFile, module)
	}
	for _, disagreement := range ModulesNoticedAtAnotherVersion(versions, notice) {
		t.Errorf("%s names %s at %s, and the binary links %s: change the version on its entry to %s, and replace its licence text with the module's own at that version if that text changed", NoticeFile, disagreement.Module, disagreement.Noticed, disagreement.Linked, disagreement.Linked)
	}
}

func TestEveryLicenceFileOfAModuleTheBinaryLinksIsCarriedByItsNoticeEntry(t *testing.T) {
	notice := rootDocument(t, NoticeFile)

	linked := source.LinkedModules(t, "./cmd/socrates")
	if len(linked) == 0 {
		t.Fatalf("the binary links no module, so this test proves nothing")
	}

	directories := make(map[string]string, len(linked))
	for _, module := range linked {
		directories[module.Path] = module.Directory
	}

	disagreements, err := ModulesWhoseLicenceTheNoticeDoesNotCarry(directories, notice)
	if err != nil {
		t.Fatalf("reading the licence files of the linked modules: %v", err)
	}
	for _, disagreement := range disagreements {
		if disagreement.File == "" {
			t.Errorf("%s holds no licence file in %s, so this test cannot check its entry in %s: state its licence by hand and extend the check", disagreement.Module, directories[disagreement.Module], NoticeFile)
			continue
		}
		t.Errorf("the entry for %s in %s does not carry %s as the linked version publishes it: copy the file from %s into the entry unchanged", disagreement.Module, NoticeFile, disagreement.File, directories[disagreement.Module])
	}
}

var licenceOfTheVisionSkillsSource = []string{
	"kunchenguid/vision",
	"MIT License",
	"Copyright (c) 2026 kunchenguid",
	"Permission is hereby granted, free of charge, to any person obtaining a copy",
	`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND`,
}

var textTheVisionSkillCarriesFromItsSource = []string{
	"It owns exactly one thing",
	"A change aligns when",
	"A change should be resisted when",
}

func TestTheTextTheVisionSkillCarriesFromKunchenguidsVisionIsCreditedInTheNotice(t *testing.T) {
	notice := rootDocument(t, NoticeFile)

	for _, one := range designskill.All() {
		if one.Name != designskill.VisionName {
			continue
		}
		for _, carried := range textTheVisionSkillCarriesFromItsSource {
			if !strings.Contains(one.Rendered(), carried) {
				continue
			}
			for _, clause := range licenceOfTheVisionSkillsSource {
				if !strings.Contains(notice, clause) {
					t.Errorf("%s for %s carries %q from kunchenguid/vision and %s carries no %q", one.Name, one.Host.Name, carried, NoticeFile, clause)
				}
			}
		}
	}
}
