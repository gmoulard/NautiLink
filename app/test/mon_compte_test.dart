import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nautilink/main.dart';
import 'package:nautilink/reel/base_locale.dart';
import 'package:nautilink/reel/stockage_session.dart';
import 'package:nautilink/screens/mon_compte.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'faux_serveur.dart';
import 'reel_widget_test.dart' show setPhone;

/// « Mon compte » de l'application mobile (D-239) : adresse e-mail affichée,
/// nom et téléphone modifiables, « Recevoir les SMS », e-mail du début et
/// notifications (D-241), même « Langue » que dans « Paramètres » (RG-PRM-03), case
/// du lien public (RG-PAR-15) et « Supprimer mon compte » (RG-CPT-14).
/// Fait paraître le champ [cle] de « Mon compte », plus bas ou plus haut.
Future<void> voir(WidgetTester tester, String cle) async {
  final champ = find.byKey(Key(cle));
  if (champ.evaluate().isEmpty) {
    final liste = find
        .descendant(
          of: find.byType(MonCompteScreen),
          matching: find.byType(Scrollable),
        )
        .first;
    // Retour en haut de l'écran, puis descente jusqu'au champ.
    await tester.drag(liste, const Offset(0, 5000));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(champ, 200, scrollable: liste);
  }
  await tester.ensureVisible(champ);
}

void main() {
  Future<(FauxServeurNautiLink, StockageSession)> ouvrir(
    WidgetTester tester,
    Locale locale,
  ) async {
    SharedPreferences.setMockInitialValues({});
    tester.platformDispatcher.localeTestValue = locale;
    tester.platformDispatcher.localesTestValue = [locale];
    addTearDown(tester.platformDispatcher.clearAllTestValues);
    final serveur = FauxServeurNautiLink()
      ..navigationEnCours = false
      ..emailVerifie = false;
    setPhone(tester);
    final session = await tester.runAsync(StockageSession.ouvrir);
    await tester.pumpWidget(
      NautiLinkApp(
        depot: serveur.depot(session!, BaseMemoire()),
        langueDuTelephone: true,
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('login-email')),
      'marin@example.org',
    );
    await tester.enterText(
      find.byKey(const Key('login-password')),
      'secret123',
    );
    await tester.tap(find.byType(FilledButton).first);
    await tester.pumpAndSettle();
    return (serveur, session);
  }

  testWidgets('« Mon compte » depuis le menu ⋮ : e-mail, nom, langue, lien '
      'public, « Supprimer mon compte » (D-239)', (tester) async {
    final (serveur, session) = await ouvrir(tester, const Locale('fr', 'FR'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Mon compte'));
    await tester.pumpAndSettle();
    expect(find.widgetWithText(AppBar, 'Mon compte'), findsOneWidget);

    // Adresse e-mail affichée, pas modifiable.
    final email = tester.widget<Text>(find.byKey(const Key('account-email')));
    expect(
      email.textSpan!.toPlainText(),
      'Adresse e-mail : marin@example.org (pas encore confirmée)',
    );

    // Nom : « Enregistrer » seulement après un changement.
    final enregistrer = find.byKey(const Key('account-save'));
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);
    await tester.enterText(find.byKey(const Key('account-name')), ' Marine ');
    await tester.pump();
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'nom': 'Marine'});
    expect(serveur.nomNavigateur, 'Marine');
    expect(tester.widget<FilledButton>(enregistrer).onPressed, isNull);

    // Case du lien public.
    expect(serveur.lienPublic, isTrue);
    await voir(tester, 'account-public-link');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-public-link')));
    await tester.pumpAndSettle();
    expect(serveur.lienPublic, isFalse);

    // Même réglage « Langue » que dans « Paramètres ».
    await voir(tester, 'account-language');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-language')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('English (anglais)').last);
    await tester.pumpAndSettle();
    expect(session.langue, 'en');
    expect(find.widgetWithText(AppBar, 'My account'), findsOneWidget);
    expect(serveur.corps['PATCH /v1/compte'], {'langue': 'en'});

    // Téléphone : enregistré au format donné, vidé pour le retirer (D-241).
    await voir(tester, 'account-phone');
    await tester.enterText(
      find.byKey(const Key('account-phone')),
      '+33612345678',
    );
    await tester.pump();
    await voir(tester, 'account-save');
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'telephone': '+33612345678'});
    expect(serveur.telephoneNavigateur, '+33612345678');
    await voir(tester, 'account-phone');
    await tester.enterText(find.byKey(const Key('account-phone')), '');
    await tester.pump();
    await voir(tester, 'account-save');
    await tester.tap(enregistrer);
    await tester.pumpAndSettle();
    expect(serveur.corps['PATCH /v1/compte'], {'telephone': null});
    expect(serveur.telephoneNavigateur, isNull);

    // « Recevoir les SMS des navigations que je suis ».
    await voir(tester, 'account-receive-sms');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-receive-sms')));
    await tester.pumpAndSettle();
    expect(serveur.recevoirSms, isFalse);

    // « Quand je suis une navigation » : e-mail du début, notifications.
    await voir(tester, 'account-emails-start');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-emails-start')));
    await tester.pumpAndSettle();
    expect(serveur.emailsDebut, isFalse);
    await voir(tester, 'account-push-photo');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-push-photo')));
    await tester.pumpAndSettle();
    expect(serveur.push, {'photo': false});
    // « Supprimer mon compte » ouvre l'écran de suppression.
    await voir(tester, 'account-delete');
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('account-delete')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('delete-account-confirm')), findsOneWidget);
  });

  testWidgets('menu ⋮ en anglais : « My account » (D-239)', (tester) async {
    await ouvrir(tester, const Locale('en', 'US'));
    await tester.tap(find.byType(PopupMenuButton<String>));
    await tester.pumpAndSettle();
    expect(find.text('My account'), findsOneWidget);
    // « Supprimer mon compte » reste aussi dans « Assistance ».
    await tester.tap(find.text('Help'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('assistance-delete-account')), findsOneWidget);
  });
}
