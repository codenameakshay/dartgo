class A<T> {
  A.named(T a);
}

class B extends A<int> {
  B() : super.named(0);
}
