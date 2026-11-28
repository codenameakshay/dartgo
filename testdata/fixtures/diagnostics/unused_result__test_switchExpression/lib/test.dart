import 'package:meta/meta.dart';

void main() {
  print(switch (methodWithAnnotation()) {
    true => true,
    _ => false,
  });
}

@useResult
bool methodWithAnnotation() => true;
