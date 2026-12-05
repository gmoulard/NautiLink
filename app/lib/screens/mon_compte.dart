import 'package:flutter/material.dart';

import '../depot/depot.dart';
import '../l10n/app_localizations.dart';
import '../reel/depot_reel.dart';
import 'compte.dart' show SupprimerCompteScreen;
import 'connexion.dart' show messageErreur;
import 'langue.dart';
import 'pied.dart';

/// « Mon compte » de l'application mobile (vraie application, D-239), sur le
/// modèle de « Mon compte » de l'Application web : adresse e-mail (affichée,
/// non modifiable par l'API), nom, téléphone, « Recevoir les SMS des
/// navigations que je suis », « Langue » (même réglage que dans « Paramètres »,
/// RG-PRM-03), « Lien public pour mes nouvelles navigations » (RG-PAR-15),
/// « Quand je suis une navigation » (e-mail du début et notifications, ces
/// dernières aussi dans « Paramètres », D-241) et « Supprimer mon compte »
/// (RG-CPT-14, aussi dans « Assistance »).
class MonCompteScreen extends StatefulWidget {
  const MonCompteScreen({super.key});

  @override
  State<MonCompteScreen> createState() => _MonCompteScreenState();
}

class _MonCompteScreenState extends State<MonCompteScreen> {
  final _nom = TextEditingController();
  final _telephone = TextEditingController();
  bool _nomLu = false;
  bool _occupe = false;
  String? _erreur;

  @override
  void dispose() {
    _nom.dispose();
    _telephone.dispose();
    super.dispose();
  }

  Future<void> _enregistrer(
    DepotReel depot,
    Map<String, Object?> champs,
  ) async {
    final l = AppLocalizations.of(context);
    setState(() {
      _occupe = true;
      _erreur = null;
    });
    try {
      await depot.modifierCompte(champs);
    } catch (e) {
      if (mounted) setState(() => _erreur = messageErreur(l, e));
    } finally {
      if (mounted) setState(() => _occupe = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = AppLocalizations.of(context);
    final depot = DepotScope.of(context) as DepotReel;
    final profil = depot.profil;
    if (!_nomLu && profil != null) {
      _nom.text = profil.nom;
      _telephone.text = profil.telephone ?? '';
      _nomLu = true;
    }
    final nom = _nom.text.trim();
    final tel = _telephone.text.trim();
    // Champs changés, envoyés par « Enregistrer » ; téléphone vide : retiré.
    final champs = <String, Object?>{
      if (profil != null && nom != profil.nom) 'nom': nom,
      if (profil != null && tel != (profil.telephone ?? ''))
        'telephone': tel.isEmpty ? null : tel,
    };
    final change = champs.isNotEmpty && nom.isNotEmpty;
    final rouge = Theme.of(context).colorScheme.error;
    return Scaffold(
      appBar: AppBar(title: Text(l.menuAccount)),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (profil != null) ...[
            Text.rich(
              key: const Key('account-email'),
              TextSpan(
                children: [
                  TextSpan(text: '${l.accountEmail} '),
                  TextSpan(
                    text: profil.email,
                    style: const TextStyle(fontWeight: FontWeight.w700),
                  ),
                  if (!profil.emailVerifie)
                    TextSpan(text: ' ${l.accountEmailNotVerified}'),
                ],
              ),
            ),
            const SizedBox(height: 16),
            TextField(
              key: const Key('account-name'),
              controller: _nom,
              maxLength: 100,
              autofillHints: const [AutofillHints.name],
              textCapitalization: TextCapitalization.words,
              decoration: InputDecoration(
                labelText: l.name,
                border: const OutlineInputBorder(),
              ),
              onChanged: (_) => setState(() {}),
            ),
            TextField(
              key: const Key('account-phone'),
              controller: _telephone,
              keyboardType: TextInputType.phone,
              autofillHints: const [AutofillHints.telephoneNumber],
              decoration: InputDecoration(
                labelText: l.phone,
                helperText: l.accountPhoneHint,
                helperMaxLines: 3,
                border: const OutlineInputBorder(),
              ),
              onChanged: (_) => setState(() {}),
            ),
            Align(
              alignment: Alignment.centerRight,
              child: FilledButton(
                key: const Key('account-save'),
                onPressed: change && !_occupe
                    ? () => _enregistrer(depot, champs)
                    : null,
                child: Text(l.save),
              ),
            ),
            if (_erreur != null) ...[
              const SizedBox(height: 8),
              Text(_erreur!, style: TextStyle(color: rouge)),
            ],
            SwitchListTile(
              key: const Key('account-receive-sms'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.accountReceiveSms),
              value: profil.recevoirSms,
              onChanged: (v) => _enregistrer(depot, {'recevoirSms': v}),
            ),
            const SizedBox(height: 8),
          ],
          ChoixLangue(key: const Key('account-language'), depot: depot),
          if (profil != null) ...[
            const SizedBox(height: 8),
            SwitchListTile(
              key: const Key('account-public-link'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.publicLinkSetting),
              subtitle: Text(l.publicLinkSettingHelp),
              value: profil.lienPublic,
              onChanged: (v) => depot.modifierLienPublic(v),
            ),
            // « Quand je suis une navigation » : e-mail du début et
            // notifications, le même réglage que dans « Paramètres » (D-241).
            const Divider(height: 32),
            Text(
              l.accountFollowTitle,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 4),
            Text(
              l.accountFollowHelp,
              style: Theme.of(context).textTheme.bodySmall,
            ),
            SwitchListTile(
              key: const Key('account-emails-start'),
              contentPadding: EdgeInsets.zero,
              title: Text(l.accountEmailsStart),
              value: profil.emailsDebut,
              onChanged: (v) => _enregistrer(depot, {'emailsDebut': v}),
            ),
            Text(l.pushTitle, style: Theme.of(context).textTheme.titleSmall),
            for (final (cle, titre) in [
              ('debut', l.pushStart),
              ('fin', l.pushEnd),
              ('photo', l.pushPhoto),
            ])
              SwitchListTile(
                key: Key('account-push-$cle'),
                contentPadding: EdgeInsets.zero,
                title: Text(titre),
                value: profil.push[cle] ?? true,
                onChanged: (v) => depot.modifierPush({cle: v}),
              ),
            Text(l.pushSosAlways),
          ],
          const Divider(height: 32),
          Card(
            child: ListTile(
              key: const Key('account-delete'),
              leading: Icon(Icons.delete_forever_outlined, color: rouge),
              title: Text(l.deleteAccount),
              subtitle: Text(l.deleteAccountHint),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => Navigator.of(context).push(
                MaterialPageRoute(
                  builder: (_) => const SupprimerCompteScreen(),
                ),
              ),
            ),
          ),
          const PiedDePage(),
        ],
      ),
    );
  }
}
