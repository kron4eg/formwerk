package formwerk

import (
	"reflect"
	"sync"
)

type fileFieldEntry struct {
	index   int
	formTag string
}

type structMeta struct {
	fields       []Field
	offsetToTag  map[uintptr]string
	structToForm map[string]string
	fileIndices  []fileFieldEntry
}

var structCache sync.Map

func getOrBuildStructMeta(rt reflect.Type) *structMeta {
	if rt == nil || rt.Kind() != reflect.Struct {
		return nil
	}
	if v, ok := structCache.Load(rt); ok {
		return v.(*structMeta)
	}
	meta := buildStructMeta(rt)
	actual, _ := structCache.LoadOrStore(rt, meta)
	return actual.(*structMeta)
}

func buildStructMeta(rt reflect.Type) *structMeta {
	meta := &structMeta{
		offsetToTag:  make(map[uintptr]string),
		structToForm: make(map[string]string),
	}

	for f := range rt.Fields() {
		formTag := f.Tag.Get("form")
		if formTag == "" || formTag == "-" {
			continue
		}

		field := buildFieldState(f, formTag)
		meta.fields = append(meta.fields, *field)
		meta.offsetToTag[f.Offset] = formTag
		meta.structToForm[f.Name] = formTag

		if field.Type == "file" {
			meta.fileIndices = append(meta.fileIndices, fileFieldEntry{
				index:   f.Index[0],
				formTag: formTag,
			})
		}
	}

	return meta
}

func cloneField(f Field) Field {
	if len(f.Options) > 0 {
		f.Options = append([]Option(nil), f.Options...)
	}
	f.Value = ""
	f.Values = nil
	f.Errors = nil
	f.FileHeaders = nil
	return f
}
