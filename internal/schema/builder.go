package schema

// Builder provides a fluent API for constructing JSON Schemas.
type Builder struct {
	schema *Schema
}

// Object creates a builder for an object schema.
func Object() *Builder {
	return &Builder{schema: &Schema{
		Type:       TypeObject,
		Properties: make(map[string]*Schema),
	}}
}

// String creates a builder for a string schema.
func String() *Builder {
	return &Builder{schema: &Schema{Type: TypeString}}
}

// Number creates a builder for a number schema.
func Number() *Builder {
	return &Builder{schema: &Schema{Type: TypeNumber}}
}

// Integer creates a builder for an integer schema.
func Integer() *Builder {
	return &Builder{schema: &Schema{Type: TypeInteger}}
}

// Boolean creates a builder for a boolean schema.
func Boolean() *Builder {
	return &Builder{schema: &Schema{Type: TypeBoolean}}
}

// Array creates a builder for an array schema.
func Array() *Builder {
	return &Builder{schema: &Schema{Type: TypeArray}}
}

// Description sets the description.
func (b *Builder) Description(desc string) *Builder {
	b.schema.Description = desc
	return b
}

// Property adds a property to an object schema.
func (b *Builder) Property(name string, prop *Schema) *Builder {
	if b.schema.Properties == nil {
		b.schema.Properties = make(map[string]*Schema)
	}
	b.schema.Properties[name] = prop
	return b
}

// Required marks fields as required on an object schema.
func (b *Builder) Required(fields ...string) *Builder {
	b.schema.Required = append(b.schema.Required, fields...)
	return b
}

// Enum sets the allowed values.
func (b *Builder) Enum(values ...any) *Builder {
	b.schema.Enum = values
	return b
}

// Minimum sets the minimum value for a number/integer.
func (b *Builder) Minimum(v float64) *Builder {
	b.schema.Minimum = &v
	return b
}

// Maximum sets the maximum value for a number/integer.
func (b *Builder) Maximum(v float64) *Builder {
	b.schema.Maximum = &v
	return b
}

// MinLength sets the minimum length for a string.
func (b *Builder) MinLength(n int) *Builder {
	b.schema.MinLength = &n
	return b
}

// MaxLength sets the maximum length for a string.
func (b *Builder) MaxLength(n int) *Builder {
	b.schema.MaxLength = &n
	return b
}

// PatternMatch sets the regex pattern for a string.
func (b *Builder) PatternMatch(pattern string) *Builder {
	b.schema.Pattern = pattern
	return b
}

// Items sets the item schema for an array.
func (b *Builder) Items(item *Schema) *Builder {
	b.schema.Items = item
	return b
}

// Build returns the constructed Schema.
func (b *Builder) Build() *Schema {
	return b.schema
}
