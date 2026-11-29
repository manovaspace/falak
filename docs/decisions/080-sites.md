---
title: ADR-080 Sites
description: Sites are core organization structure that contain every inventory location and provide both an authorization scope and a money dimension.
rule: "Keep «مرکز» as core organization structure with one default site per organization and exactly one site per location, and use a site as both an access scope and a money dimension."
status: accepted
date: 2026-11-28
supersedes: []
superseded_by: []
amends: []
related: [052, 079, 081, 083, 084]
enforced_by: "planned: apps/api/internal/modules/structure/sites_integration_test.go:TestProvisioningCreatesDefaultSite (manovaspace/falak#465); planned: apps/api/internal/modules/inventory/locations_integration_test.go:TestLocationRequiresExactlyOneSite (manovaspace/falak#465); planned: apps/api/internal/modules/identity/scope_test.go:TestSiteScopeContainment (manovaspace/falak#466); planned: apps/api/internal/modules/expenses/site_scope_integration_test.go:TestFinanceSiteScopeContract (manovaspace/falak#467)"
scope: clients
tags: [architecture, structure, sites, tenancy, authorization, finance]
---

# ADR-080: Sites

## Status

Accepted, 2026-11-28. The owner accepted this decision in the
[money design ADR plan](../design/2026-11-26-money-domain-model.md#28-adrs-what-they-are-and-what-the-owner-decides).

## Context

Finance, People and Inventory all need a stable organization unit below the tenant. Inventory
locations alone cannot provide it: a branch may contain several locations, and finance and People
must work when Inventory is not subscribed. Authorization also needs a scope between the whole
organization and a single inventory location.

The accepted [site model](../design/2026-11-26-money-domain-model.md#9-sites-مرکز-and-locations)
and [IAM scope rules](../design/2026-11-27-iam-design.md#6-scopes) define that shared unit without
moving core structure into Inventory.

## Decision

### Core structure

A site is named «مرکز». Every organization receives exactly one initial site, «مرکز اصلی», during
provisioning. A single-site tenant never sees the word in its ordinary workflow.

Site names are tenant-owned, but site types are closed: `branch` (شعبه), `production` (کارگاه یا
آشپزخانه مرکزی), `warehouse` (انبار مرکزی), `office` (دفتر) and `virtual` (برند آنلاین).

Every inventory location belongs to exactly one site through a non-null `site_id`; the location
tree lives inside that site. A location cannot float outside the site hierarchy or belong to two
sites.

Sites belong to a core `structure` module, not to Inventory. Finance and People therefore retain
sites without an Inventory subscription. Other modules resolve structure through ports rather than
reading structure tables directly, preserving ADR-052's module boundary.

### Access scope and money dimension

A site is both:

- an authorization scope for roles and records, including engagements; and
- a money dimension on entries and entry lines. A null money `site_id` means organization-wide
  overhead, not an unknown site.

Authorization containment is `org ⊃ site ⊃ location`. A grant on a site covers that site and every
location inside it. The location-to-site map comes through the structure port and is cached per
request. Checks remain default-deny, and one assignment still names one scope; choosing several
sites creates several assignments.

List handlers use `AllowedScopes` and filter to the caller's permitted sites. Records with no site
are visible only to organization-scoped grants. A write naming a site requires permission on that
site. Moving a record between sites requires permission on both. Every module store applies these
rules, not only Inventory, and a site-scoped caller must not read or write another site's records.

## Rejected alternatives

- Owning sites in Inventory was rejected because Finance and People need the same structure even
  when Inventory is disabled.
- Nullable or many-to-many location ownership was rejected because it would make containment and
  operational responsibility ambiguous.
- Open site-type behavior was rejected. Tenants may choose names, but the system relies on the
  closed type set.
- Location-only authorization was rejected because it cannot express site-wide money, sales,
  engagements or management access.

## Consequences

- Provisioning always creates «مرکز اصلی», and every existing or new location has one deterministic
  structural parent.
- Site grants automatically cover contained locations, while organization-only records remain
  invisible to site-only callers.
- Finance and People can use sites without acquiring an Inventory dependency.
- Structure provisioning, location integrity, scope containment and finance scope require separate
  integration and contract coverage, as listed in `enforced_by`; all of those tests are planned,
  not claims of current implementation.
