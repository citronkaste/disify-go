package disify

import (
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// These checks compare the client with public/openapi.yaml. scripts/test-sdks.sh
// mounts the file and sets DISIFY_OPENAPI; elsewhere (for example a module
// checkout without the repository) they are skipped because the file is absent.
func openAPI(t *testing.T) string {
	t.Helper()
	path := os.Getenv("DISIFY_OPENAPI")
	if path == "" {
		t.Skip("DISIFY_OPENAPI is not set; run scripts/test-sdks.sh go")
	}
	spec, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(spec)
}

// jsonFields lists the JSON names of a struct's fields.
func jsonFields(t reflect.Type) []string {
	var names []string
	for i := 0; i < t.NumField(); i++ {
		names = append(names, strings.Split(t.Field(i).Tag.Get("json"), ",")[0])
	}
	sort.Strings(names)
	return names
}

// schemaProperties returns the keys directly under `properties:` of a schema
// (or nested object) whose key line is at the given indent.
func schemaProperties(t *testing.T, spec, schema string, indent int) []string {
	t.Helper()
	pad := strings.Repeat(" ", indent)
	start := strings.Index(spec, "\n"+pad+schema+":\n")
	if start < 0 {
		t.Fatalf("schema %s not found", schema)
	}
	lines := strings.Split(spec[start+1:], "\n")[1:]
	var names []string
	inProps := false
	key := regexp.MustCompile(`^` + pad + `    ([a-z_]+):`)
	for _, line := range lines {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, pad+" ") {
			break
		}
		if line == pad+"  properties:" {
			inProps = true
			continue
		}
		if inProps {
			if m := key.FindStringSubmatch(line); m != nil {
				names = append(names, m[1])
			}
		}
	}
	sort.Strings(names)
	return names
}

func TestResultFieldsMatchTheOpenAPISchema(t *testing.T) {
	spec := openAPI(t)
	want := schemaProperties(t, spec, "EmailValidationResult", 4)
	if len(want) == 0 {
		t.Fatal("no properties found in EmailValidationResult")
	}
	if got := jsonFields(reflect.TypeOf(Result{})); !reflect.DeepEqual(got, want) {
		t.Fatalf("Result fields differ from the schema\n got: %v\nwant: %v", got, want)
	}
}

func TestNestedTypesMatchTheOpenAPISchema(t *testing.T) {
	spec := openAPI(t)
	// Nested objects are written inline, so find them by their key line under
	// EmailValidationResult. Each sits at indent 8.
	cases := map[string]reflect.Type{
		"domain_info": reflect.TypeOf(DomainInfo{}),
		"email_auth":  reflect.TypeOf(EmailAuth{}),
		"domain_age":  reflect.TypeOf(DomainAge{}),
		"spam_trap":   reflect.TypeOf(SpamTrap{}),
	}
	for name, typ := range cases {
		want := schemaProperties(t, spec, name, 8)
		if got := jsonFields(typ); !reflect.DeepEqual(got, want) {
			t.Errorf("%s fields differ\n got: %v\nwant: %v", name, got, want)
		}
	}
}

func TestEndpointsFeaturesAndServerMatchTheOpenAPISpec(t *testing.T) {
	spec := openAPI(t)
	for _, path := range []string{"\n  /email/{email}:\n    get:", "\n  /domain/{domain}:\n    get:"} {
		if !strings.Contains(spec, path) {
			t.Errorf("spec lacks %q", strings.TrimSpace(path))
		}
	}
	if !strings.Contains(spec, "servers:\n  - url: "+DefaultBaseURL+"\n") {
		t.Errorf("spec server is not %s", DefaultBaseURL)
	}
	m := regexp.MustCompile(`\(spf,dkim,dmarc,domain_age,inbox_provider,deliverability\)`).FindString(spec)
	if m == "" {
		t.Fatal("feature list not found in the Features parameter")
	}
	var names []string
	for _, f := range []Feature{FeatureSPF, FeatureDKIM, FeatureDMARC, FeatureDomainAge, FeatureInboxProvider, FeatureDeliverability} {
		names = append(names, string(f))
	}
	if want := "(" + strings.Join(names, ",") + ")"; m != want {
		t.Errorf("features = %s, spec says %s", want, m)
	}
}
