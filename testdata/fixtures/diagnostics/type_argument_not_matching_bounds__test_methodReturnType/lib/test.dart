class A {}
class B {}
class G<E extends A> {}
class C {
  G<B> m() => throw 0;
}
