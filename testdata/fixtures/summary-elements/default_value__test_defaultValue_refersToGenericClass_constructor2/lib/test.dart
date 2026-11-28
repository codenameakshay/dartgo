abstract class A<T> {}

class B<T> implements A<T> {
  const B();
}

class C<T> implements A<Iterable<T>> {
  const C([A<T> a = const B()]);
}
