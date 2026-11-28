class A<T> {
  const A();
  void m() {
    const A<List<T>>();
  }
}
