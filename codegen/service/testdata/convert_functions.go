package testdata

var ConvertExternalNameCode = `// ConvertToExternalNameT creates an instance of ExternalNameT initialized from
// t.
func (t *ExternalNameType) ConvertToExternalNameT() *testdata.ExternalNameT {
	v := &testdata.ExternalNameT{}
	if t.String != nil {
		v.String = *t.String
	}
	return v
}
`

var ConvertExternalNameRequiredCode = `// ConvertToExternalNameT creates an instance of ExternalNameT initialized from
// t.
func (t *ExternalNameType) ConvertToExternalNameT() *testdata.ExternalNameT {
	v := &testdata.ExternalNameT{
		String: t.String,
	}
	return v
}
`

var ConvertExternalNameWithInitialismCode = `// ConvertToApiNameT creates an instance of ApiNameT initialized from t.
func (t *ExternalNameWithInitialismType) ConvertToApiNameT() *testdata.ApiNameT {
	v := &testdata.ApiNameT{}
	if t.String != nil {
		v.String = *t.String
	}
	return v
}
`
