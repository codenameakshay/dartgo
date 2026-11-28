class C {
  String foo = '';
  @override
  operator ==(dynamic other) => other is C && foo == other.foo;
}
