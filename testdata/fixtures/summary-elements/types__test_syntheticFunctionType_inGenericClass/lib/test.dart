class C<T, U> {
  var v = f() ? (T t, U u) => 0 : (T t, U u) => 1;
}

bool f() => false;
