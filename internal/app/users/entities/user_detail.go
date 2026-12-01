package entities

// UserFilter specifies persistence-agnostic lookup criteria for finding a user.
type UserFilter struct {
	ID           *int64
	ContactValue *string
}

// IsEmpty reports whether no lookup criteria were provided.
func (f UserFilter) IsEmpty() bool {
	return f.ID == nil && f.ContactValue == nil
}

// UserDetailOption applies a lookup criterion to a UserFilter (OCP).
type UserDetailOption interface {
	Apply(*UserFilter)
}

type userDetailOptionFn func(*UserFilter)

func (fn userDetailOptionFn) Apply(f *UserFilter) { fn(f) }

// NewUserFilter builds a UserFilter from the provided options.
func NewUserFilter(opts ...UserDetailOption) UserFilter {
	var filter UserFilter
	for _, opt := range opts {
		if opt != nil {
			opt.Apply(&filter)
		}
	}
	return filter
}

func WithID(id int64) UserDetailOption {
	return userDetailOptionFn(func(f *UserFilter) { f.ID = &id })
}

func WithContactValue(contactValue string) UserDetailOption {
	return userDetailOptionFn(func(f *UserFilter) { f.ContactValue = &contactValue })
}
