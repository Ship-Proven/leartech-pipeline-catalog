package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestChartRepository_PrefersTheClustersPublishedAnswer proves the preview reads the chart
// repository the CLUSTER publishes before it guesses one from the registry keys.
//
// Measured on customer17, 2026-12-28: the guess (DOCKER_REGISTRY/DOCKER_REGISTRY_ORG + "-charts")
// is right on the build cluster by layout and wrong on every customer — org
// `sp-customer17-4ec6/apps`, charts `sp-customer17-4ec6/app-charts`, guess `.../apps-charts`.
// A preview that guessed would fail to pull its own chart, naming a registry instead of the guess.
//
// proven-by: TestChartRepository_PrefersTheClustersPublishedAnswer
func TestChartRepository_PrefersTheClustersPublishedAnswer(t *testing.T) {
	t.Setenv("DOCKER_REGISTRY", "us-east1-docker.pkg.dev")
	t.Setenv("DOCKER_REGISTRY_ORG", "sp-customer17-4ec6/apps")
	t.Setenv("JX_CHART_REPOSITORY", "")
	t.Setenv("CHART_REPOSITORY", "us-east1-docker.pkg.dev/sp-customer17-4ec6/app-charts")
	if got := chartRepository(); got != "us-east1-docker.pkg.dev/sp-customer17-4ec6/app-charts" {
		t.Fatalf("chartRepository() = %q, want the cluster's published CHART_REPOSITORY", got)
	}
}

// TestChartRepository_FallsBackToTheDerivationOnAClusterWithoutIt proves the build cluster — whose
// profile carries neither key — keeps working: org `oci` + `-charts` IS its chart repo.
//
// proven-by: TestChartRepository_FallsBackToTheDerivationOnAClusterWithoutIt
func TestChartRepository_FallsBackToTheDerivationOnAClusterWithoutIt(t *testing.T) {
	t.Setenv("DOCKER_REGISTRY", "us-central1-docker.pkg.dev/product-first")
	t.Setenv("DOCKER_REGISTRY_ORG", "oci")
	t.Setenv("CHART_REPOSITORY", "")
	t.Setenv("JX_CHART_REPOSITORY", "")
	if got := chartRepository(); got != "us-central1-docker.pkg.dev/product-first/oci-charts" {
		t.Fatalf("chartRepository() = %q, want the derived build-cluster chart repo", got)
	}
}

// TestWriteJXValues_UsesThePublishedChartRepository proves the written preview/jx-values.yaml
// carries that value — that file is what the preview helmfile reads.
//
// proven-by: TestWriteJXValues_UsesThePublishedChartRepository
func TestWriteJXValues_UsesThePublishedChartRepository(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOCKER_REGISTRY", "us-east1-docker.pkg.dev")
	t.Setenv("DOCKER_REGISTRY_ORG", "sp-customer17-4ec6/apps")
	t.Setenv("CHART_REPOSITORY", "us-east1-docker.pkg.dev/sp-customer17-4ec6/app-charts")
	t.Setenv("JX_CHART_REPOSITORY", "")
	if err := writeJXValues(dir, "customer17.shipproven.com"); err != nil {
		t.Fatalf("writeJXValues: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "preview", "jx-values.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "us-east1-docker.pkg.dev/sp-customer17-4ec6/app-charts") {
		t.Fatalf("preview/jx-values.yaml does not carry the cluster's chart repository:\n%s", b)
	}
}
