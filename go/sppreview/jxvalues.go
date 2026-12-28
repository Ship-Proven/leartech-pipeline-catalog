package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// writeJXValues writes preview/jx-values.yaml from the cluster's identity.
//
// THE FILE IS A PLACEHOLDER IN EVERY SERVICE REPO:
//
//	# Replaced by jx preview create at runtime with cluster's jxRequirements.
//	dummy: value
//
// and the preview helmfiles then read `.Values.jxRequirements.cluster.chartRepository`. Measured
// across five repos the complete set of keys any preview helmfile uses is:
//
//	cluster.chartRepository   the OCI chart repository the release lives in
//	ingress.domain            the hostname suffix the preview answers on
//
// both of which this cluster already publishes in jx-cluster-config. So writing two keys from the
// cluster is what lets an UNCHANGED preview helmfile deploy with no JX in the path.
//
// ChartRepository has no direct ConfigMap key: it is the registry plus the org's chart repository,
// because that is how the estate publishes charts (…/product-first + oci-charts).
func writeJXValues(dir, domain string) error {
	chartRepo := chartRepository()
	if chartRepo == "" {
		return fmt.Errorf("no chart repository: set CHART_REPOSITORY (or JX_CHART_REPOSITORY), or DOCKER_REGISTRY and DOCKER_REGISTRY_ORG")
	}
	if domain == "" {
		return fmt.Errorf("no ingress domain: set DOMAIN (the preview host is <app>-pr<n>.<DOMAIN>)")
	}

	body := fmt.Sprintf(""+
		"# Written by sp-preview create. Replaces the placeholder every service repo carries, which\n"+
		"# jx preview used to overwrite at runtime. Only these two keys are read by any preview\n"+
		"# helmfile in this estate, and both are the cluster's own facts.\n"+
		"jxRequirements:\n"+
		"  cluster:\n"+
		"    chartRepository: %q\n"+
		"  ingress:\n"+
		"    domain: %q\n", chartRepo, domain)

	path := filepath.Join(dir, "preview", "jx-values.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

// chartRepository is the OCI chart repository a preview pulls its own chart from.
//
// THE ORDER IS THE BUG THIS FIXES, measured on customer17 2026-12-28: the preview helmfile
// reads `jxRequirements.cluster.chartRepository`, and the only way to GUESS it from the two
// registry keys is `<DOCKER_REGISTRY>/<DOCKER_REGISTRY_ORG>-charts`. That guess is right on the
// build cluster purely by layout (org `oci`, charts `oci-charts`) and WRONG on every customer,
// whose apps repo and chart repo are named independently
//
//	DOCKER_REGISTRY_ORG = sp-customer17-4ec6/apps
//	CHART_REPOSITORY    = us-east1-docker.pkg.dev/sp-customer17-4ec6/app-charts
//	guess               = us-east1-docker.pkg.dev/sp-customer17-4ec6/apps-charts  (404)
//
// so the customer's preview would fail to pull the chart with a 403/404 that names a registry,
// not the guess. The cluster PUBLISHES the answer in sp-cluster-profile as `CHART_REPOSITORY`
// (the same key the release task reads to push the chart); read it first, and fall back to the
// derivation only for a cluster that does not carry it.
//
// proven-by: TestChartRepository_PrefersTheClustersPublishedAnswer
func chartRepository() string {
	for _, k := range []string{"CHART_REPOSITORY", "JX_CHART_REPOSITORY"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	registry := os.Getenv("DOCKER_REGISTRY")
	org := os.Getenv("DOCKER_REGISTRY_ORG")
	if registry != "" && org != "" {
		return fmt.Sprintf("%s/%s-charts", registry, org)
	}
	return ""
}
