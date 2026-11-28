class I<T> {}
typedef A = I<int>;
mixin M implements I<String> {}
class C = A with M;
