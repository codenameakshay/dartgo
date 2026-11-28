abstract class C {
  T m<T>();
}

void f(C c) {
  c.m() as int;
}
