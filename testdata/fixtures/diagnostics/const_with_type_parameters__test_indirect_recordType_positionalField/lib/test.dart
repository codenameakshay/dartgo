class A<T> {
  const A();
  void m() {
    const A<(T, int)>();
  }
}
