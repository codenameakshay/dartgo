import 'package:meta/meta.dart';

void get f async => await v;

@doNotStore
Future<String> get v async => '';
