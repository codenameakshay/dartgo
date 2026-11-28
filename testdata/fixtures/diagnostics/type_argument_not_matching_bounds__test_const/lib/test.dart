class A {}
class B {}
class G<E extends A> {
  const G();
}
f() { return const G<B>(); }
