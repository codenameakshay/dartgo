abstract class C {
  T m<T>();
}

int f(C c) {
  return c.m();
}
