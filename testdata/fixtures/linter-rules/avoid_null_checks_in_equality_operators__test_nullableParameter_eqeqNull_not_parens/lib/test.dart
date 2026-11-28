class C {
  String foo = '';
  @override
  operator ==(Object? other) =>
          !((other) == null) && (other) is C && foo == (other.foo);
}
