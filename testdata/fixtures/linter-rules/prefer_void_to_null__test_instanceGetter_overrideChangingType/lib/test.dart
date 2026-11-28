abstract class C {
  Object? get foo;
}

class D extends C {
  @override
  Null get foo => null;
}
