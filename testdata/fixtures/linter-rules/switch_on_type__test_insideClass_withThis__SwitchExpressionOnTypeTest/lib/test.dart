class A {
  void m() {
    (switch (this.runtimeType) {
      const (A) => null,
      _ => null,
    });
  }
}
