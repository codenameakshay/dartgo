void f<T>(T a) {}
class A<U> {
  void m([void Function(U) fn = f<U>]) {}
}
