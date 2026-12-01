class C {
  static T identity<T>(T value) => value;
}

C f(C value) => .identity<C>.call(value);
