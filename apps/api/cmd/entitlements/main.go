// Command entitlements is the operator switch for an organization's modules,
// its plan catalog and its subscriptions.
// It is deliberately not an HTTP route: billing will drive the same rows later.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
)

const usage = `usage:
  entitlements enable  --org <uuid> --module <inventory|finance|people>
  entitlements disable --org <uuid> --module <inventory|finance|people>
  entitlements list    [--org <uuid>] [--module <inventory|finance|people>]
  entitlements plan list
  entitlements plan set --key <key> --name-fa <name> --name-en <name> --modules <inventory,finance,people>
                        [--limit-seats N] [--limit-active-items N] [--limit-expenses-per-month N]
                        [--limit-storage-bytes N] [--inactive]
  entitlements subscription list [--org <uuid>]
  entitlements subscription set --org <uuid> --plan <key> [--status active|trial|suspended] --reason <text>`

// commandFlags names the flags each command accepts. A flag that belongs to
// another command is refused rather than ignored.
var commandFlags = map[string][]string{
	"enable":            {"org", "module"},
	"disable":           {"org", "module"},
	"list":              {"org", "module"},
	"plan list":         {},
	"plan set":          {"key", "name-fa", "name-en", "modules", "limit-seats", "limit-active-items", "limit-expenses-per-month", "limit-storage-bytes", "inactive"},
	"subscription list": {"org"},
	"subscription set":  {"org", "plan", "status", "reason"},
}

// operatorStore is the part of the Postgres store this command uses.
type operatorStore interface {
	Enable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	Disable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	List(ctx context.Context, orgID *uuid.UUID, module *entitlements.Module) ([]entitlements.Record, error)
	ListPlans(ctx context.Context) ([]entitlements.Plan, error)
	UpsertPlan(ctx context.Context, plan entitlements.Plan) (entitlements.Plan, error)
	ListSubscriptions(ctx context.Context) ([]entitlements.Subscription, error)
	SetSubscription(ctx context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (entitlements.Subscription, error)
}

// options holds every flag value. parseArgs fills only the flags the command
// accepts.
type options struct {
	org, module                              string
	key, nameFA, nameEN, modules             string
	limitSeats, limitActiveItems             string
	limitExpensesPerMonth, limitStorageBytes string
	inactive                                 bool
	plan, status, reason                     string
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	name, opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := migrations.EnsureCurrent(db); err != nil {
		return err
	}
	return dispatch(ctx, entitlements.NewPostgresStore(db), name, opts, out)
}

// parseArgs reads the command name and its flags. A grouped command (plan,
// subscription) takes its subcommand as the next word, and the name it returns
// is "plan set", "subscription list" and so on.
func parseArgs(args []string) (string, options, error) {
	if len(args) == 0 {
		return "", options{}, errors.New(usage)
	}
	name := args[0]
	rest := args[1:]
	if name == "plan" || name == "subscription" {
		if len(rest) == 0 {
			return "", options{}, fmt.Errorf("%s needs a subcommand\n%s", name, usage)
		}
		name = name + " " + rest[0]
		rest = rest[1:]
	}
	allowed, known := commandFlags[name]
	if !known {
		return "", options{}, fmt.Errorf("unknown command %q; use enable, disable, list, plan or subscription\n%s", name, usage)
	}

	var opts options
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.org, "org", "", "organization UUID")
	flags.StringVar(&opts.module, "module", "", "module name")
	flags.StringVar(&opts.key, "key", "", "plan key")
	flags.StringVar(&opts.nameFA, "name-fa", "", "plan name in Persian")
	flags.StringVar(&opts.nameEN, "name-en", "", "plan name in English")
	flags.StringVar(&opts.modules, "modules", "", "comma list of the modules the plan allows")
	flags.StringVar(&opts.limitSeats, "limit-seats", "", "seat limit; omitted means unlimited")
	flags.StringVar(&opts.limitActiveItems, "limit-active-items", "", "active item limit; omitted means unlimited")
	flags.StringVar(&opts.limitExpensesPerMonth, "limit-expenses-per-month", "", "expenses per calendar month; omitted means unlimited")
	flags.StringVar(&opts.limitStorageBytes, "limit-storage-bytes", "", "storage limit in bytes; omitted means unlimited")
	flags.BoolVar(&opts.inactive, "inactive", false, "store the plan as inactive")
	flags.StringVar(&opts.plan, "plan", "", "plan key")
	flags.StringVar(&opts.status, "status", "", "subscription status: active, trial or suspended (default active)")
	flags.StringVar(&opts.reason, "reason", "", "why the subscription changed; required")
	if err := flags.Parse(rest); err != nil {
		return "", options{}, err
	}
	if flags.NArg() > 0 {
		return "", options{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	var stray []string
	flags.Visit(func(flag *flag.Flag) {
		if !slices.Contains(allowed, flag.Name) {
			stray = append(stray, "--"+flag.Name)
		}
	})
	if len(stray) > 0 {
		return "", options{}, fmt.Errorf("%s does not take %s", name, strings.Join(stray, ", "))
	}
	return name, opts, nil
}

// dispatch runs one parsed command against the store.
func dispatch(ctx context.Context, store operatorStore, name string, opts options, out io.Writer) error {
	switch name {
	case "enable", "disable", "list":
		return runCommand(ctx, store, name, opts.org, opts.module, out)
	case "plan list":
		return runPlanList(ctx, store, out)
	case "plan set":
		return runPlanSet(ctx, store, opts, out)
	case "subscription list":
		return runSubscriptionList(ctx, store, opts.org, out)
	case "subscription set":
		return runSubscriptionSet(ctx, store, opts, out)
	default:
		return fmt.Errorf("unknown command %q", name)
	}
}

// runCommand is the testable part of the module commands: validation, the
// store call and the output.
func runCommand(ctx context.Context, store operatorStore, command, rawOrg, rawModule string, out io.Writer) error {
	switch command {
	case "enable", "disable":
		orgID, err := parseOrg(rawOrg)
		if err != nil {
			return err
		}
		module, err := parseRequiredModule(rawModule)
		if err != nil {
			return err
		}
		if command == "enable" {
			err = store.Enable(ctx, orgID, module, operatorActor())
		} else {
			err = store.Disable(ctx, orgID, module, operatorActor())
		}
		if err != nil {
			return fmt.Errorf("cannot %s %s for %s: %w", command, module, orgID, err)
		}
		if _, err := fmt.Fprintf(out, "%s\t%s\t%t\t%s\n", orgID, module, command == "enable", ""); err != nil {
			return err
		}
		return nil

	case "list":
		var orgFilter *uuid.UUID
		if rawOrg != "" {
			orgID, err := parseOrg(rawOrg)
			if err != nil {
				return err
			}
			orgFilter = &orgID
		}
		var moduleFilter *entitlements.Module
		if rawModule != "" {
			module, err := entitlements.ParseModule(rawModule)
			if err != nil {
				return err
			}
			moduleFilter = &module
		}
		records, err := store.List(ctx, orgFilter, moduleFilter)
		if err != nil {
			return err
		}
		for _, record := range records {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%t\t%s\n", record.OrgID, record.Module, record.Enabled, formatValidUntil(record.ValidUntil)); err != nil {
				return err
			}
		}
		return nil

	default:
		return fmt.Errorf("unknown command %q; use enable, disable, or list", command)
	}
}

var planHeader = []string{"key", "name_en", "modules", "limit_seats", "limit_active_items", "limit_expenses_per_month", "limit_storage_bytes", "active"}

func runPlanList(ctx context.Context, store operatorStore, out io.Writer) error {
	plans, err := store.ListPlans(ctx)
	if err != nil {
		return err
	}
	rows := make([][]string, 0, len(plans))
	for _, plan := range plans {
		rows = append(rows, planRow(plan))
	}
	return writeTable(out, planHeader, rows)
}

func runPlanSet(ctx context.Context, store operatorStore, opts options, out io.Writer) error {
	plan, err := planFromOptions(opts)
	if err != nil {
		return err
	}
	stored, err := store.UpsertPlan(ctx, plan)
	if err != nil {
		return fmt.Errorf("cannot set plan %s: %w", plan.Key, err)
	}
	return writeTable(out, planHeader, [][]string{planRow(stored)})
}

var subscriptionHeader = []string{"org_id", "plan_key", "status", "ends_at", "updated_at"}

func runSubscriptionList(ctx context.Context, store operatorStore, rawOrg string, out io.Writer) error {
	var orgFilter *uuid.UUID
	if rawOrg != "" {
		orgID, err := parseOrg(rawOrg)
		if err != nil {
			return err
		}
		orgFilter = &orgID
	}
	subscriptions, err := store.ListSubscriptions(ctx)
	if err != nil {
		return err
	}
	rows := make([][]string, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		if orgFilter != nil && subscription.OrgID != *orgFilter {
			continue
		}
		rows = append(rows, subscriptionRow(subscription))
	}
	return writeTable(out, subscriptionHeader, rows)
}

func runSubscriptionSet(ctx context.Context, store operatorStore, opts options, out io.Writer) error {
	orgID, err := parseOrg(opts.org)
	if err != nil {
		return err
	}
	if strings.TrimSpace(opts.plan) == "" {
		return errors.New("--plan is required")
	}
	status := strings.TrimSpace(opts.status)
	if status == "" {
		status = entitlements.SubscriptionActive
	}
	reason := strings.TrimSpace(opts.reason)
	if reason == "" {
		return errors.New("--reason is required; say why the subscription changed")
	}
	subscription, err := store.SetSubscription(ctx, orgID, strings.TrimSpace(opts.plan), status, operatorActor(), reason)
	if err != nil {
		return fmt.Errorf("cannot set subscription for %s: %w", orgID, err)
	}
	return writeTable(out, subscriptionHeader, [][]string{subscriptionRow(subscription)})
}

// planFromOptions builds the plan a plan set command stores. Every required
// flag is checked here so the operator gets the flag name, not a store error.
func planFromOptions(opts options) (entitlements.Plan, error) {
	if strings.TrimSpace(opts.key) == "" {
		return entitlements.Plan{}, errors.New("--key is required")
	}
	key, err := entitlements.ParsePlanKey(opts.key)
	if err != nil {
		return entitlements.Plan{}, err
	}
	if strings.TrimSpace(opts.nameFA) == "" {
		return entitlements.Plan{}, errors.New("--name-fa is required")
	}
	if strings.TrimSpace(opts.nameEN) == "" {
		return entitlements.Plan{}, errors.New("--name-en is required")
	}
	if strings.TrimSpace(opts.modules) == "" {
		return entitlements.Plan{}, fmt.Errorf("--modules is required; valid modules: %s", entitlements.ValidModuleList())
	}
	modules, err := parseModules(opts.modules)
	if err != nil {
		return entitlements.Plan{}, err
	}
	seats, err := parseLimit("limit-seats", opts.limitSeats)
	if err != nil {
		return entitlements.Plan{}, err
	}
	activeItems, err := parseLimit("limit-active-items", opts.limitActiveItems)
	if err != nil {
		return entitlements.Plan{}, err
	}
	expenses, err := parseLimit("limit-expenses-per-month", opts.limitExpensesPerMonth)
	if err != nil {
		return entitlements.Plan{}, err
	}
	storage, err := parseLimit("limit-storage-bytes", opts.limitStorageBytes)
	if err != nil {
		return entitlements.Plan{}, err
	}
	return entitlements.Plan{
		Key:     key,
		NameFa:  strings.TrimSpace(opts.nameFA),
		NameEn:  strings.TrimSpace(opts.nameEN),
		Modules: modules,
		Limits: entitlements.Limits{
			Seats:            seats,
			ActiveItems:      activeItems,
			ExpensesPerMonth: expenses,
			StorageBytes:     storage,
		},
		Active: !opts.inactive,
	}, nil
}

// parseModules reads a comma list of module names. An empty entry is an error,
// so a stray comma never silently changes the plan.
func parseModules(raw string) ([]entitlements.Module, error) {
	parts := strings.Split(raw, ",")
	modules := make([]entitlements.Module, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return nil, errors.New("--modules has an empty entry")
		}
		module, err := entitlements.ParseModule(part)
		if err != nil {
			return nil, err
		}
		modules = append(modules, module)
	}
	return modules, nil
}

// parseLimit reads one limit flag. An empty value is unlimited (nil).
func parseLimit(flagName, raw string) (*int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("--%s must be a whole number", flagName)
	}
	if value < 0 {
		return nil, fmt.Errorf("--%s must not be negative", flagName)
	}
	return &value, nil
}

func planRow(plan entitlements.Plan) []string {
	return []string{
		plan.Key,
		plan.NameEn,
		formatModules(plan.Modules),
		formatLimit(plan.Limits.Seats),
		formatLimit(plan.Limits.ActiveItems),
		formatLimit(plan.Limits.ExpensesPerMonth),
		formatLimit(plan.Limits.StorageBytes),
		strconv.FormatBool(plan.Active),
	}
}

func subscriptionRow(subscription entitlements.Subscription) []string {
	endsAt := "-"
	if subscription.EndsAt != nil {
		endsAt = subscription.EndsAt.UTC().Format(time.RFC3339)
	}
	return []string{
		subscription.OrgID.String(),
		subscription.PlanKey,
		subscription.Status,
		endsAt,
		subscription.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// writeTable prints an aligned table with a header row. Cells are separated by
// two spaces, so the output reads well in a terminal.
func writeTable(out io.Writer, header []string, rows [][]string) error {
	widths := make([]int, len(header))
	for i, cell := range header {
		widths[i] = len(cell)
	}
	for _, row := range rows {
		for i, cell := range row {
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	writeRow := func(cells []string) error {
		var line strings.Builder
		for i, cell := range cells {
			if i > 0 {
				line.WriteString("  ")
			}
			line.WriteString(cell)
			if i < len(cells)-1 {
				line.WriteString(strings.Repeat(" ", widths[i]-len(cell)))
			}
		}
		line.WriteString("\n")
		_, err := io.WriteString(out, line.String())
		return err
	}
	if err := writeRow(header); err != nil {
		return err
	}
	for _, row := range rows {
		if err := writeRow(row); err != nil {
			return err
		}
	}
	return nil
}

// operatorActor names the unix operator who ran the command. The audit row is
// the only record of who toggled a module; a missing account is still a named
// actor.
func operatorActor() string {
	name := ""
	if current, err := user.Current(); err == nil {
		name = current.Username
	}
	if name == "" {
		name = os.Getenv("USER")
	}
	if name == "" {
		name = os.Getenv("LOGNAME")
	}
	if name == "" {
		name = "unknown"
	}
	return iamaudit.ActorOperatorPrefix + name
}

func parseOrg(raw string) (uuid.UUID, error) {
	if raw == "" {
		return uuid.Nil, errors.New("--org is required")
	}
	orgID, err := uuid.Parse(raw)
	if err != nil || orgID == uuid.Nil {
		return uuid.Nil, errors.New("--org must be a UUID")
	}
	return orgID, nil
}

func parseRequiredModule(raw string) (entitlements.Module, error) {
	if raw == "" {
		return "", fmt.Errorf("--module is required; valid modules: %s", entitlements.ValidModuleList())
	}
	return entitlements.ParseModule(raw)
}

func formatValidUntil(validUntil sql.NullTime) string {
	if !validUntil.Valid {
		return ""
	}
	return validUntil.Time.UTC().Format(time.RFC3339)
}

// formatModules lists a plan's modules, or "-" when the plan allows none.
func formatModules(modules []entitlements.Module) string {
	if len(modules) == 0 {
		return "-"
	}
	names := make([]string, len(modules))
	for i, module := range modules {
		names[i] = string(module)
	}
	return strings.Join(names, ",")
}

// formatLimit prints a limit, or "-" when it is unlimited.
func formatLimit(value *int64) string {
	if value == nil {
		return "-"
	}
	return strconv.FormatInt(*value, 10)
}
