class C {
  late void Function<T>(T) f;
}

void Function(int) foo(C c) {
  return (c).f;
}
