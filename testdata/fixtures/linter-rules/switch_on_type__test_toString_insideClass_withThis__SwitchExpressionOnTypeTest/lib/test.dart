class A {
  void m() {
    (switch (this.toString()) {
      'A' => null,
      _ => null,
    });
  }
}
