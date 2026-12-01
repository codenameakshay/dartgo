class A<T> {
  T m<U>(U value) => throw 0;
}

A<T> make<T>() => A<T>();
