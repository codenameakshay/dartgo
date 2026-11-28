void f() {
  (switch (toString()) {
    'int' => null,
    _ => null,
  });
}

String toString() => '';
