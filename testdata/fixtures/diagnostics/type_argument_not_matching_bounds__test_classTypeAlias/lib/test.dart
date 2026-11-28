class A {}
class B {}
mixin C {}
class G<E extends A> {}
class D = G<B> with C;
