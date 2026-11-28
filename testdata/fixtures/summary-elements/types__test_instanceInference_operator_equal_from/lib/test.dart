import 'nullSafe.dart';

class X1 extends NullSafeDefault {
  bool operator ==(other) => false;
}

class X2 extends NullSafeObject {
  bool operator ==(other) => false;
}

class X3 extends NullSafeInt {
  bool operator ==(other) => false;
}
