class A<T> {
  const A();
}
typedef TA<T> = A<T>;

const a = TA.new;
