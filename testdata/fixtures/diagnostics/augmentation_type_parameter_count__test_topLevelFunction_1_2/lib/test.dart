void f<T>() {}
augment void f<T, U>();

void g() {
  f<int>();
}
