import 'dart:io';

import 'package:yaml/yaml.dart';

void main(List<String> paths) {
  for (final path in paths) {
    print('=== ${path.split('/').last}');
    try {
      loadYamlNode(File(path).readAsStringSync());
      print('ok');
    } on YamlException catch (error) {
      final start = error.span!.start;
      print(
        'line ${start.line + 1}, column ${start.column + 1}: ${error.message}',
      );
    }
  }
}
