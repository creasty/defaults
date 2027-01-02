package defaults_test

import (
	"errors"
	"testing"

	"github.com/creasty/defaults"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type rejectedDefaultWithJSON struct {
	Text string
	JSON string
}

func (r *rejectedDefaultWithJSON) UnmarshalText([]byte) error {
	r.Text = "partial text"
	return errors.New("not text")
}

func (r *rejectedDefaultWithJSON) UnmarshalJSON(data []byte) error {
	r.JSON = string(data)
	return nil
}

type rejectedDefaultWithTags struct {
	Name string `default:"inner"`
}

func (r *rejectedDefaultWithTags) UnmarshalText([]byte) error {
	r.Name = "partial text"
	return errors.New("not text")
}

func (r *rejectedDefaultWithTags) UnmarshalJSON([]byte) error {
	r.Name = "partial JSON"
	return errors.New("not JSON")
}

func TestSet_DiscardsRejectedTextBeforeJSON(t *testing.T) {
	var value struct {
		Setting rejectedDefaultWithJSON `default:"42"`
	}

	require.NoError(t, defaults.Set(&value))
	assert.Empty(t, value.Setting.Text)
	assert.Equal(t, "42", value.Setting.JSON)
}

func TestSet_DiscardsRejectedTextBeforeWalkingDefaults(t *testing.T) {
	var value struct {
		Setting rejectedDefaultWithTags `default:"{}"`
	}

	require.NoError(t, defaults.Set(&value))
	assert.Equal(t, "inner", value.Setting.Name)
}

type rejectedDefaultWithWhitespace struct {
	Name    string
	Partial string
}

func (r *rejectedDefaultWithWhitespace) UnmarshalJSON(data []byte) error {
	if data[0] == ' ' {
		r.Partial = "partial JSON"
		return errors.New("leading whitespace")
	}
	r.Name = string(data)
	return nil
}

func TestSet_DiscardsRejectedJSONBeforeKindFallback(t *testing.T) {
	var value struct {
		Setting rejectedDefaultWithWhitespace `default:" {\"name\":\"value\"}"`
	}

	require.NoError(t, defaults.Set(&value))
	assert.Empty(t, value.Setting.Partial)
	assert.Equal(t, `{"name":"value"}`, value.Setting.Name)
}
