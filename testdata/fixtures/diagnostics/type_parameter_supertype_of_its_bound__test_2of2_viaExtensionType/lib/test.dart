extension type A<T>(T it) {}

class B<T1 extends A<T2>, T2 extends T1> {}
