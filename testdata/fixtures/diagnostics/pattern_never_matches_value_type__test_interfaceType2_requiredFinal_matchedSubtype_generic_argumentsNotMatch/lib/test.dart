void f(B x) {
  if (x case A<D> _) {}
}

final class A<T> {}
final class B extends A<C> {}
final class C {}
final class D {}
