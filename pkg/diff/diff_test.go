package diff

import (
	"reflect"
	"testing"
)

func TestGenerateFieldChanges_EmptyContainerAdded(t *testing.T) {
	tests := []struct {
		name   string
		before map[string]interface{}
		after  map[string]interface{}
		want   map[string]FieldChange
	}{
		{
			name:   "empty slice field added",
			before: map[string]interface{}{"spec": map[string]interface{}{}},
			after: map[string]interface{}{"spec": map[string]interface{}{
				"tolerations": []interface{}{},
			}},
			want: map[string]FieldChange{
				"spec.tolerations": {From: nil, To: []interface{}{}},
			},
		},
		{
			name:   "empty map nested in new map",
			before: map[string]interface{}{"spec": map[string]interface{}{}},
			after: map[string]interface{}{"spec": map[string]interface{}{
				"volume": map[string]interface{}{
					"name":     "v",
					"emptyDir": map[string]interface{}{},
				},
			}},
			want: map[string]FieldChange{
				"spec.volume.name":     {From: nil, To: "v"},
				"spec.volume.emptyDir": {From: nil, To: map[string]interface{}{}},
			},
		},
		{
			name:   "empty map appended as list element",
			before: map[string]interface{}{"items": []interface{}{1}},
			after:  map[string]interface{}{"items": []interface{}{1, map[string]interface{}{}}},
			want: map[string]FieldChange{
				"items[1]": {From: nil, To: map[string]interface{}{}},
			},
		},
		{
			name:   "non-empty map added yields leaves only",
			before: map[string]interface{}{"spec": map[string]interface{}{}},
			after: map[string]interface{}{"spec": map[string]interface{}{
				"volume": map[string]interface{}{"name": "v"},
			}},
			want: map[string]FieldChange{
				"spec.volume.name": {From: nil, To: "v"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateFieldChanges(tt.before, tt.after, "")
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("generateFieldChanges() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestGenerateFieldChanges_Removed(t *testing.T) {
	tests := []struct {
		name   string
		before map[string]interface{}
		after  map[string]interface{}
		want   map[string]FieldChange
	}{
		{
			name: "non-empty map removed",
			before: map[string]interface{}{"labels": map[string]interface{}{
				"gone": map[string]interface{}{"a": 1},
			}},
			after: map[string]interface{}{"labels": map[string]interface{}{}},
			want: map[string]FieldChange{
				"labels.gone.a": {From: 1, To: nil},
			},
		},
		{
			name:   "scalar removed",
			before: map[string]interface{}{"x": "v"},
			after:  map[string]interface{}{},
			want: map[string]FieldChange{
				"x": {From: "v", To: nil},
			},
		},
		{
			name: "empty map removed",
			before: map[string]interface{}{"spec": map[string]interface{}{
				"emptyDir": map[string]interface{}{},
			}},
			after: map[string]interface{}{"spec": map[string]interface{}{}},
			want: map[string]FieldChange{
				"spec.emptyDir": {From: map[string]interface{}{}, To: nil},
			},
		},
		{
			name: "empty slice removed",
			before: map[string]interface{}{"spec": map[string]interface{}{
				"tolerations": []interface{}{},
			}},
			after: map[string]interface{}{"spec": map[string]interface{}{}},
			want: map[string]FieldChange{
				"spec.tolerations": {From: []interface{}{}, To: nil},
			},
		},
		{
			name: "list element removed",
			before: map[string]interface{}{"items": []interface{}{
				1, map[string]interface{}{"k": "v"},
			}},
			after: map[string]interface{}{"items": []interface{}{1}},
			want: map[string]FieldChange{
				"items[1].k": {From: "v", To: nil},
			},
		},
		{
			name:   "null-valued field added",
			before: map[string]interface{}{},
			after:  map[string]interface{}{"x": nil},
			want: map[string]FieldChange{
				"x": {From: nil, To: nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateFieldChanges(tt.before, tt.after, "")
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("generateFieldChanges() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
