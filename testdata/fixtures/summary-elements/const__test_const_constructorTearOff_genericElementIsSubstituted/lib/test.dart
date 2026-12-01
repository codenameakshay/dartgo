class A<T> {
  const A();
}
typedef TA<T> = A<T>;

const inferred = TA.new;
const explicit = TA<int>.new;
