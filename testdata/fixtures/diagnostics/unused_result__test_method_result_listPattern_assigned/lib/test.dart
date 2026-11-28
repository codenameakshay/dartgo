import 'package:meta/meta.dart';

f() {
  var [a] = g();
  print(a);
}

@useResult
List<String> g() => [];
