void f(A<D> x) {
  if (x case B _) {}
}

class A<T> {}
final class B extends A<C> {}
final class C {}
final class D {}
