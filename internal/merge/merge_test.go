package merge_test

import (
	"reflect"
	"testing"

	"github.com/psmohan/configmate/internal/merge"
)

func TestMerge(t *testing.T) {
	tests := map[string]struct {
		dst      map[string]interface{}
		src      map[string]interface{}
		expected map[string]interface{}
	}{
		"simple override": {
			dst:      map[string]interface{}{"key": "value1"},
			src:      map[string]interface{}{"key": "value2"},
			expected: map[string]interface{}{"key": "value2"},
		},
		"add new key": {
			dst:      map[string]interface{}{"key1": "value1"},
			src:      map[string]interface{}{"key2": "value2"},
			expected: map[string]interface{}{"key1": "value1", "key2": "value2"},
		},
		"nested merge": {
			dst: map[string]interface{}{
				"db": map[string]interface{}{
					"host": "localhost",
					"port": 5432,
				},
			},
			src: map[string]interface{}{
				"db": map[string]interface{}{
					"port": 3306,
					"user": "admin",
				},
			},
			expected: map[string]interface{}{
				"db": map[string]interface{}{
					"host": "localhost",
					"port": 3306,
					"user": "admin",
				},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			result := merge.Merge(tc.dst, tc.src)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("expected %+v, got %+v", tc.expected, result)
			}
		})
	}
}

func TestMergeMany(t *testing.T) {
	map1 := map[string]interface{}{"key1": "value1"}
	map2 := map[string]interface{}{"key2": "value2"}
	map3 := map[string]interface{}{"key1": "override"}

	result := merge.MergeMany(map1, map2, map3)

	expected := map[string]interface{}{
		"key1": "override",
		"key2": "value2",
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %+v, got %+v", expected, result)
	}
}
