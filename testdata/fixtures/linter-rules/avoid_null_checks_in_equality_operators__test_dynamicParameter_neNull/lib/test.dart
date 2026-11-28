class C {
  String foo = '';
  @override
  operator ==(dynamic other) {
    return other != null && other is C && foo == other.foo;
  }
}
