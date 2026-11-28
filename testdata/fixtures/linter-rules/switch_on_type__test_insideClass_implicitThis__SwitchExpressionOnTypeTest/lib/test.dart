class A {
  void m() {
    (switch (runtimeType) {
      const (A) => null,
      _ => null,
    });
  }
}
