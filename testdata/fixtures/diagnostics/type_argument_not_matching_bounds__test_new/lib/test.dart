class A {}
class B {}
class G<E extends A> {}
f() { return new G<B>(); }
