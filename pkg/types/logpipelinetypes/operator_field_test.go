package logpipelinetypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldPathValidate(t *testing.T) {
	testCases := []struct {
		name   string
		path   FieldPath
		errMsg string
	}{
		{name: "Body", path: "body"},
		{name: "Attributes", path: "attributes"},
		{name: "BodyNested", path: "body.user.id"},
		{name: "AttributesDotted", path: "attributes.level"},
		{name: "AttributesBracket", path: `attributes["http.method"]`},
		{name: "ResourceBracket", path: `resource["service.name"]`},
		{name: "Mixed", path: `attributes.test["a.b"].value`},
		{name: "Empty", path: "", errMsg: "is required"},
		{name: "UnknownRoot", path: "message", errMsg: "must start with body, attributes or resource"},
		{name: "RootPrefixOnly", path: "bodyx", errMsg: "must start with body, attributes or resource"},
		{name: "Expression", path: "attributes.a + 1", errMsg: "must be a field"},
		{name: "IndexNotString", path: "attributes[0]", errMsg: "must be a field"},
		{name: "FunctionCall", path: "lower(attributes.a)", errMsg: "must be a field"},
		{name: "Unparseable", path: "attributes.(", errMsg: "must be a field"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.path.Validate()
			if testCase.errMsg == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMsg)
		})
	}
}

func TestRegexValidate(t *testing.T) {
	testCases := []struct {
		name   string
		regex  Regex
		errMsg string
	}{
		{name: "Valid", regex: `^(?P<level>\w+)$`},
		{name: "Empty", regex: "", errMsg: "is required"},
		{name: "Unclosed", regex: "(?P<a>", errMsg: "missing closing )"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.regex.Validate()
			if testCase.errMsg == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMsg)
		})
	}
}

func TestRegexNamedGroups(t *testing.T) {
	testCases := []struct {
		name  string
		regex Regex
		want  int
	}{
		{name: "None", regex: `^\w+$`, want: 0},
		{name: "UnnamedOnly", regex: `^(\w+)$`, want: 0},
		{name: "Two", regex: `^(?P<a>\w+) (\d) (?P<b>.*)$`, want: 2},
		{name: "Invalid", regex: "(", want: 0},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, testCase.regex.NamedGroups())
		})
	}
}

func TestGrokPatternValidate(t *testing.T) {
	testCases := []struct {
		name    string
		pattern GrokPattern
		errMsg  string
	}{
		{name: "Valid", pattern: "%{IP:client} %{WORD:method}"},
		{name: "Empty", pattern: "", errMsg: "is required"},
		{name: "UnknownPatternName", pattern: "%{NOPE:x}", errMsg: "NOPE"},
		{name: "InvalidRegex", pattern: "%{IP:client} (", errMsg: "missing closing )"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.pattern.Validate()
			if testCase.errMsg == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMsg)
		})
	}
}

func TestTimeLayoutValidate(t *testing.T) {
	testCases := []struct {
		name       string
		layout     TimeLayout
		layoutType TimeLayoutType
		errMsg     string
	}{
		{name: "Epoch", layout: "ms", layoutType: TimeLayoutTypeEpoch},
		{name: "EpochFraction", layout: "s.us", layoutType: TimeLayoutTypeEpoch},
		{name: "Strptime", layout: "%Y-%m-%dT%H:%M:%S%z", layoutType: TimeLayoutTypeStrptime},
		{name: "Empty", layout: "", layoutType: TimeLayoutTypeEpoch, errMsg: "is required"},
		{name: "EpochUnknown", layout: "minutes", layoutType: TimeLayoutTypeEpoch, errMsg: "must be one of s, ms, us, ns, s.ms, s.us, s.ns"},
		{name: "StrptimeUnknownDirective", layout: "%Q", layoutType: TimeLayoutTypeStrptime, errMsg: "unsupported ctimefmt directive: %Q"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.layout.Validate(testCase.layoutType)
			if testCase.errMsg == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMsg)
		})
	}
}

func TestSeverityMappingValidate(t *testing.T) {
	testCases := []struct {
		name    string
		mapping SeverityMapping
		errMsg  string
	}{
		{name: "Nil"},
		{name: "AllLevels", mapping: SeverityMapping{"trace": {"t"}, "debug": {"d"}, "info": {"i"}, "warn": {"w"}, "error": {"e"}, "fatal": {"f"}}},
		{name: "UnknownLevel", mapping: SeverityMapping{"critical": {"crit"}}, errMsg: `"critical" is not a severity level`},
		{name: "UppercaseLevel", mapping: SeverityMapping{"ERROR": {"E"}}, errMsg: `"ERROR" is not a severity level`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.mapping.Validate()
			if testCase.errMsg == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMsg)
		})
	}
}
