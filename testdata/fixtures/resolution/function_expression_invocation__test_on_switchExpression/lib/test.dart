void f(Object? x) {
  (switch (x) {
    _ => foo,
  }());
}

void foo() {}
