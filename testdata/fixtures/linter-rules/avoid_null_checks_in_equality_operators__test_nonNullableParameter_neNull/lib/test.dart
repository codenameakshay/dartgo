class C {
  String foo = '';
  @override
  operator ==(Object other) {
    return other != null && other is C && foo == other.foo;
  }
}
