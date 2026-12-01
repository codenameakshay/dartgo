class A<T> {
  const A();
  void m() {
    const A<({int count, T value})>();
  }
}
