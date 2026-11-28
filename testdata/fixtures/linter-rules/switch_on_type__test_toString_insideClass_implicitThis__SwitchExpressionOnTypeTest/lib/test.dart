class A {
  void m() {
    (switch (toString()) {
      'A' => null,
      _ => null,
    });
  }
}
