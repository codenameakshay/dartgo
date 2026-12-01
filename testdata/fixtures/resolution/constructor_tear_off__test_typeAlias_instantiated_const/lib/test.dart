class A<T> {
  const A();
}
typedef TA = A<int>;

const a = TA.new;
