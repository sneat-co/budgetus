import { TestBed } from '@angular/core/testing';
import { provideIonicAngular } from '@ionic/angular';
import {
  IImportBudgetTargetsPrompt,
  ImportBudgetTargetsCardComponent,
} from './import-budget-targets-card.component';

const PROMPT: IImportBudgetTargetsPrompt = {
  title: 'Share your budget targets with this space?',
  body: 'They become visible to everyone in this space.',
  detail: 'The most recently edited target is kept. Hidden amounts are not imported.',
  confirm: 'Import and share',
  dismiss: 'Keep them on this device',
};

function createCard(busy = false) {
  TestBed.configureTestingModule({ providers: [provideIonicAngular()] });
  const fixture = TestBed.createComponent(ImportBudgetTargetsCardComponent);
  fixture.componentRef.setInput('prompt', PROMPT);
  fixture.componentRef.setInput('busy', busy);
  fixture.detectChanges();
  return fixture;
}

describe('ImportBudgetTargetsCardComponent', () => {
  beforeEach(() => TestBed.resetTestingModule());

  it('shows the words it is given, not words of its own', () => {
    // The wording is the promise the import is made under. It lives in the
    // runtime, next to the code that acts on the answer, so that a template
    // edit here cannot quietly change what the member agreed to.
    const text = createCard().nativeElement.textContent as string;
    expect(text).toContain(PROMPT.title);
    expect(text).toContain(PROMPT.body);
    expect(text).toContain(PROMPT.detail);
    expect(text).toContain(PROMPT.confirm);
    expect(text).toContain(PROMPT.dismiss);
  });

  it('emits confirmed when the member agrees', () => {
    const fixture = createCard();
    let confirmed = 0;
    fixture.componentInstance.confirmed.subscribe(() => confirmed++);

    const buttons = fixture.nativeElement.querySelectorAll('ion-button');
    buttons[0].click();

    expect(confirmed).toBe(1);
  });

  it('emits dismissed when the member declines', () => {
    const fixture = createCard();
    let dismissed = 0;
    fixture.componentInstance.dismissed.subscribe(() => dismissed++);

    const buttons = fixture.nativeElement.querySelectorAll('ion-button');
    buttons[1].click();

    expect(dismissed).toBe(1);
  });

  it('disables both buttons while an import is in flight', () => {
    const fixture = createCard(true);
    const buttons = fixture.nativeElement.querySelectorAll('ion-button');

    expect(buttons[0].disabled).toBe(true);
    expect(buttons[1].disabled).toBe(true);
  });

  it('shows a spinner only while busy', () => {
    const fixture = createCard(false);
    expect(fixture.nativeElement.querySelector('ion-spinner')).toBeNull();

    fixture.componentRef.setInput('busy', true);
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('ion-spinner')).not.toBeNull();
  });
});

describe('ImportBudgetTargetsCardComponent accessibility', () => {
  beforeEach(() => TestBed.resetTestingModule());

  it('marks the confirm button busy for assistive technology', () => {
    const fixture = createCard(true);
    const confirm = fixture.nativeElement.querySelectorAll('ion-button')[0];
    expect(confirm.getAttribute('aria-busy')).toBe('true');
  });

  it('is not busy when idle', () => {
    const fixture = createCard(false);
    const confirm = fixture.nativeElement.querySelectorAll('ion-button')[0];
    expect(confirm.getAttribute('aria-busy')).toBe('false');
  });

  it('hides the decorative spinner from assistive technology', () => {
    // The button keeps its own label and aria-busy carries the state, so
    // announcing the spinner too would only add noise.
    const fixture = createCard(true);
    const spinner = fixture.nativeElement.querySelector('ion-spinner');
    expect(spinner?.getAttribute('aria-hidden')).toBe('true');
  });
});
