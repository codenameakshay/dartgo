class C {
  String foo = '';
  @override
  operator ==(Object? other) => other is C && foo == other?.foo;
}
