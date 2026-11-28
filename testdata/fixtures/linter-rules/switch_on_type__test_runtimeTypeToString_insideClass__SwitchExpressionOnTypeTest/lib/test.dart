class A {
  void m() {
    (switch (runtimeType.toString()) {
      'A' => null,
      _ => null,
    });
  }
}
