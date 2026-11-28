import 'package:meta/meta.dart';
void f() {
  g<Object>();
  g();
}

@optionalTypeArgs
void g<T extends Object>() {}
