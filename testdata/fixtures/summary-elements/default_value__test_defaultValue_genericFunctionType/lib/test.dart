class A<T> {
  const A();
}

class B {
  void foo({a: const A<Function()>()}) {}
}
