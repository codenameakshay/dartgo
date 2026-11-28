void f<T>(T a) {}
class A<U> {
  void m() {
    const c = f<List<U>>;
  }
}
