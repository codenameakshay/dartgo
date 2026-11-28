class A {}
class B {}
class G<E extends A> {}
G<B> g = (throw 0);
