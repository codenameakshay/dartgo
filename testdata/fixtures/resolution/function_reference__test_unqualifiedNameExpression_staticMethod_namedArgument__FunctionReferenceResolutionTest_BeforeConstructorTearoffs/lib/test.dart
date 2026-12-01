class C<S, V> {
  C({required F<S, V> callback});
}

class A<T> {}

typedef F<S, V> = V Function(A<S>);

class D<S> {
  static A<T> id<T>(A<T> value) => value;

  void g() {
    C<S, A<S>>(callback: id);
  }
}
