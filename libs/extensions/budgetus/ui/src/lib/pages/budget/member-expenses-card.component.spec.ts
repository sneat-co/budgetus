import { TestBed } from '@angular/core/testing';
import { provideIonicAngular } from '@ionic/angular';
import {
  BUDGETUS_SERVICE,
  IBudgetRollup,
  IBudgetusService,
} from '@sneat/extension-budgetus-contract';
import { Observable } from 'rxjs';
import { MemberExpensesCardComponent } from './member-expenses-card.component';

const EMPTY_ROLLUP: IBudgetRollup = {
  byCurrency: [],
  window: { fromMonthISO: '2026-01', months: 12 },
  excludedItems: [],
};

/** A service whose watchBudget reports whether its subscription is still live. */
function trackingService(): {
  service: Partial<IBudgetusService>;
  subscribeCount: () => number;
  teardownCount: () => number;
} {
  let subscribes = 0;
  let teardowns = 0;
  const service: Partial<IBudgetusService> = {
    watchBudget: () =>
      new Observable<IBudgetRollup>((subscriber) => {
        subscribes++;
        subscriber.next(EMPTY_ROLLUP);
        return () => {
          teardowns++;
        };
      }),
  };
  return {
    service,
    subscribeCount: () => subscribes,
    teardownCount: () => teardowns,
  };
}

describe('MemberExpensesCardComponent subscription lifetime', () => {
  function createCard(service?: Partial<IBudgetusService>) {
    TestBed.configureTestingModule({
      providers: [
        provideIonicAngular(),
        ...(service
          ? [{ provide: BUDGETUS_SERVICE, useValue: service }]
          : []),
      ],
    });
    const fixture = TestBed.createComponent(MemberExpensesCardComponent);
    fixture.componentRef.setInput('contactID', 'contact1');
    fixture.componentRef.setInput('spaceID', 'space1');
    fixture.detectChanges();
    return fixture;
  }

  // The budget watch is a live subscription. If it outlives the component, every
  // visit to a member page leaves one behind.
  it('releases its budget subscription when the component is destroyed', () => {
    const tracker = trackingService();
    const fixture = createCard(tracker.service);
    expect(tracker.subscribeCount()).toBe(1);
    expect(tracker.teardownCount()).toBe(0);

    fixture.destroy();

    expect(tracker.teardownCount()).toBe(1);
  });

  it('releases the previous subscription when the inputs change', () => {
    const tracker = trackingService();
    const fixture = createCard(tracker.service);
    expect(tracker.subscribeCount()).toBe(1);

    fixture.componentRef.setInput('contactID', 'contact2');
    fixture.detectChanges();

    expect(tracker.subscribeCount()).toBe(2);
    expect(tracker.teardownCount()).toBe(1);

    fixture.destroy();
    expect(tracker.teardownCount()).toBe(2);
  });

  it('renders nothing and subscribes to nothing when budgetus is not enabled', () => {
    // The card is embeddable on a host member page that may not have budgetus.
    const fixture = createCard(undefined);
    expect((fixture.nativeElement as HTMLElement).textContent?.trim()).toBe('');
    fixture.destroy();
  });

  it('normalizes a long contactID before matching member buckets', () => {
    const tracker = trackingService();
    TestBed.configureTestingModule({
      providers: [
        provideIonicAngular(),
        { provide: BUDGETUS_SERVICE, useValue: tracker.service },
      ],
    });
    const fixture = TestBed.createComponent(MemberExpensesCardComponent);
    fixture.componentRef.setInput('contactID', 'contact1@space1');
    fixture.componentRef.setInput('spaceID', 'space1');
    fixture.detectChanges();
    expect(
      (fixture.componentInstance as unknown as { $memberID: () => string })
        .$memberID(),
    ).toBe('contact1');
    fixture.destroy();
  });
});
