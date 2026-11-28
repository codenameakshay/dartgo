class A<T> {
  T foo() => throw 0;
}

augment class A<T> {
  augment T foo() => throw 0;
}
