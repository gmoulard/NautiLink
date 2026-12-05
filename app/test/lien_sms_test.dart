import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/config.dart';
import 'package:nautilink/screens/home.dart';

void main() {
  test('les liens des SMS mènent à app.nautilink.org (D-236)', () {
    expect(kWebUrl, 'https://app.nautilink.org/nautilink');
    expect(
      voyagePageUrl('n1'),
      'https://app.nautilink.org/nautilink/navigations/n1',
    );
  });
}
