package automapper

import (
	"fmt"
	"reflect"
	"time"
)

//go:generate mockgen -destination=./automapper_mock.go -source=./automapper.go -package=automapper

type AutoMapper interface {
	Map(source, destination any) error
}

func AutoMapperFactory() AutoMapper {
	return NewAutoMapper()
}

func NewAutoMapper() AutoMapper {
	return &autoMapper{
		supportedCustomDataTypes: []reflect.Type{
			reflect.TypeOf(time.Time{}),
		},
	}
}

type autoMapper struct {
	supportedCustomDataTypes []reflect.Type
}

// Map fills out the fields in dest with values from source. All fields in the
// destination object must exist in the source object.
//
// Object hierarchies with nested structs and slices are supported, as long as
// type types of nested structs/slices follow the same rules, i.e. all fields
// in destination structs must be found on the source struct.
//
// Embedded/anonymous structs are supported
//
// Values that are not exported/not public will not be mapped.
func (am *autoMapper) Map(source, dest interface{}) error {
	destType := reflect.TypeOf(dest)
	if destType.Kind() != reflect.Ptr {
		return fmt.Errorf(pointerTypeErrorDescription)
	}
	sourceVal := reflect.ValueOf(source)
	destVal := reflect.ValueOf(dest).Elem()

	return am.mapValues(sourceVal, destVal)
}

func (am *autoMapper) mapValues(sourceVal, destVal reflect.Value) error {
	destType := destVal.Type()
	destKind := destType.Kind()

	if am.isSupportedCustomDataType(destType) && destType == sourceVal.Type() {
		destVal.Set(sourceVal)
		return nil
	}

	if destKind == reflect.Struct {
		if sourceVal.Type().Kind() == reflect.Ptr {
			if sourceVal.IsNil() {
				// If source is nil, it maps to an empty struct
				sourceVal = reflect.New(sourceVal.Type().Elem())
			}
			sourceVal = sourceVal.Elem()
		}

		for i := 0; i < destVal.NumField(); i++ {
			if err := am.mapField(sourceVal, destVal, i); err != nil {
				return err
			}
		}
	} else if destType == sourceVal.Type() {
		destVal.Set(sourceVal)
	} else if destType.Kind() == reflect.Ptr {
		if am.valueIsNil(sourceVal) {
			return nil
		}

		val := reflect.New(destType.Elem())
		if err := am.mapValues(sourceVal, val.Elem()); err != nil {
			return err
		}

		destVal.Set(val)
	} else if destType.Kind() == reflect.Slice {
		return am.mapSlice(sourceVal, destVal)
	} else {
		return fmt.Errorf(autoMapperKindNotSupportedErrorDescription, destVal.Type(), sourceVal.Type())
	}
	return nil
}

func (am *autoMapper) mapSlice(sourceVal, destVal reflect.Value) error {
	destType := destVal.Type()
	length := sourceVal.Len()
	target := reflect.MakeSlice(destType, length, length)
	for j := 0; j < length; j++ {
		val := reflect.New(destType.Elem()).Elem()
		if err := am.mapValues(sourceVal.Index(j), val); err != nil {
			return err
		}

		target.Index(j).Set(val)
	}

	if length == 0 {
		if err := am.verifyArrayTypesAreCompatible(sourceVal, destVal); err != nil {
			return err
		}
	}
	destVal.Set(target)

	return nil
}

func (am *autoMapper) verifyArrayTypesAreCompatible(sourceVal, destVal reflect.Value) error {
	dummyDest := reflect.New(reflect.PtrTo(destVal.Type()))
	dummySource := reflect.MakeSlice(sourceVal.Type(), 1, 1)
	return am.mapValues(dummySource, dummyDest.Elem())
}

func (am *autoMapper) mapField(source, destVal reflect.Value, i int) error {
	destType := destVal.Type()
	fieldName := destType.Field(i).Name
	defer func() {
		if r := recover(); r != nil {
			// logger.Info(fmt.Sprintf("Error mapping field: %s. DestType: %v. SourceType: %v. Error: %v", fieldName, destType, source.Type(), r))
		}
	}()

	destField := destVal.Field(i)
	if destType.Field(i).Anonymous && am.isSupportedCustomDataType(destType.Field(i).Type) {
		source := source.FieldByName(fieldName)
		return am.mapValues(source, destField)
	} else {
		if am.valueIsContainedInNilEmbeddedType(source, fieldName) {
			return nil
		}
		sourceField := source.FieldByName(fieldName)

		if (sourceField == reflect.Value{}) {
			if destField.Kind() == reflect.Struct {
				return am.mapValues(source, destField)
			} else {
				for i := 0; i < source.NumField(); i++ {
					if source.Field(i).Kind() != reflect.Struct {
						continue
					}
					if sourceField = source.Field(i).FieldByName(fieldName); (sourceField != reflect.Value{}) {
						break
					}
				}
			}
		}
		return am.mapValues(sourceField, destField)
	}
}

func (am *autoMapper) isSupportedCustomDataType(dataType reflect.Type) bool {
	for _, t := range am.supportedCustomDataTypes {
		if dataType == t {
			return true
		}
	}
	return false
}

func (am *autoMapper) valueIsNil(value reflect.Value) bool {
	return value.Type().Kind() == reflect.Ptr && value.IsNil()
}

func (am *autoMapper) valueIsContainedInNilEmbeddedType(source reflect.Value, fieldName string) bool {
	structField, _ := source.Type().FieldByName(fieldName)
	ix := structField.Index
	if len(structField.Index) > 1 {
		parentField := source.FieldByIndex(ix[:len(ix)-1])
		if am.valueIsNil(parentField) {
			return true
		}
	}
	return false
}
