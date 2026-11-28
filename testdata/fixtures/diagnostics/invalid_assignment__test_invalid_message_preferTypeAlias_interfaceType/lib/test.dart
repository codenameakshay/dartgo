typedef A<T> = List<T>;

void f(A<int> a) {
  A<String> b = a;
}
