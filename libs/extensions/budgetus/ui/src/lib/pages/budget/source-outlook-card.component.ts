import { CurrencyPipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  input,
  output,
} from '@angular/core';
import {
  IonBadge,
  IonButton,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardSubtitle,
  IonCardTitle,
  IonItem,
  IonItemDivider,
  IonItemGroup,
  IonLabel,
  IonList,
  IonNote,
  IonText,
} from '@ionic/angular';
import { Decimal64p2Pipe } from '@sneat/components';
import {
  IBudgetOutlookResponse,
  IBudgetOutlookSourceStatus,
  IBudgetSourceAttributionTotals,
  IBudgetSourceEffect,
} from '../../entries';

@Component({
  selector: 'budgetus-source-outlook-card',
  templateUrl: './source-outlook-card.component.html',
  imports: [
    CurrencyPipe,
    Decimal64p2Pipe,
    IonBadge,
    IonButton,
    IonCard,
    IonCardContent,
    IonCardHeader,
    IonCardSubtitle,
    IonCardTitle,
    IonItem,
    IonItemDivider,
    IonItemGroup,
    IonLabel,
    IonList,
    IonNote,
    IonText,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SourceOutlookCardComponent {
  readonly outlook = input.required<IBudgetOutlookResponse>();
  readonly spaceID = input('');
  readonly contactNames = input<Readonly<Record<string, string>>>({});
  readonly assetNames = input<Readonly<Record<string, string>>>({});
  readonly surpriseEffectIDs = input<ReadonlySet<string>>(new Set());
  readonly revealSurprises = input(false);
  readonly editEffect = output<IBudgetSourceEffect>();
  readonly openSource = output<IBudgetSourceEffect>();

  protected hasSourcePage(effect: IBudgetSourceEffect): boolean {
    const owner = effect.owner;
    if (owner.spaceID !== this.spaceID()) return false;
    return (
      (owner.extensionID === 'calendarius' &&
        owner.entityType === 'happening') ||
      (owner.extensionID === 'assetus' && owner.entityType === 'asset') ||
      (owner.extensionID === 'splitus' && owner.entityType === 'bill')
    );
  }

  protected canAdjustTarget(effect: IBudgetSourceEffect): boolean {
    return (
      effect.override?.editable === true &&
      (effect.override.currentTargetMinor !== undefined ||
        effect.override.suggestedTargetMinor !== undefined) &&
      (effect.override.currency !== undefined || effect.currency !== undefined)
    );
  }

  protected targetUnavailableReason(effect: IBudgetSourceEffect): string {
    return (
      effect.override?.unavailableReason ||
      'A reliable monthly amount and currency are not available yet'
    );
  }

  protected name(
    allocation: IBudgetSourceAttributionTotals,
    names: Readonly<Record<string, string>>,
  ): string {
    return names[allocation.id] || allocation.id;
  }

  protected effectAmount(effect: IBudgetSourceEffect): number | undefined {
    // The backend already applies series targets to each effect. A monthly
    // target can be distributed across several occurrences, so displaying the
    // raw target here would repeat the whole month on every row.
    return effect.amountMinor;
  }

  protected isMasked(effect: IBudgetSourceEffect): boolean {
    return (
      !this.revealSurprises() && this.surpriseEffectIDs().has(effect.effectID)
    );
  }

  protected sourceReasonMessage(
    reason: IBudgetOutlookSourceStatus['reasons'][number],
  ): string {
    return reason.code === 'pricing_option_not_selected'
      ? 'Choose the agreed pricing option for activities with more than one price.'
      : reason.message;
  }
}
