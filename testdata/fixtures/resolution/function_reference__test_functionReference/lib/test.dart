typedef Fn = void Function<U>(U);

void Function(int) foo(Fn f) {
  return f;
}
