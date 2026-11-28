import 'package:meta/meta.dart';

f() {
  var {'a' : a} = g();
  print(a);
}

@useResult
Map<String, String> g() => {};
