typedef A<T> = T Function();

void f(A<int> a) {
  A<String> b = a;
}
