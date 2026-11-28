import 'test.dart' as prefix;

void NonType<T>() {}
f() {
  new prefix.NonType<int>.named();
}
