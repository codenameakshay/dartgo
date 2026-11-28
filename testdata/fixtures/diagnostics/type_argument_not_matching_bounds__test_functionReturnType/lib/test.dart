class A {}
class B {}
class G<E extends A> {}
G<B> f() => throw 0;
