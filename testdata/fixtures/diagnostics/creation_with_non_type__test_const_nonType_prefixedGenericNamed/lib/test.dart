import 'test.dart' as prefix;

void NonType<T>() {}
f() {
  const prefix.NonType<int>.named();
}
