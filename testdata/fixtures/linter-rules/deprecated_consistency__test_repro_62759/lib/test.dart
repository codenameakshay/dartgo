class C {
  @deprecated
  int? deprecatedField;

  int? deprecatedParameter;

  C({this.deprecatedField, @deprecated this.deprecatedParameter});
}
