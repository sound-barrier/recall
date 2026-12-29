import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia, storeToRefs } from 'pinia'
import { ref, toRaw } from 'vue'

import { useMatchesStore } from '@/stores/matches'
import { useAppStore } from '@/stores/app'
import { useParseStore } from '@/stores/parse'
import { useSettingsStore } from '@/stores/settings'
import { getQueryClient } from '@/queries/client'
import { qk } from '@/queries/keys'
import { seedQuery } from '@/test-utils/queryTestUtils'
import { useMatchesGroup } from '@/composables/matches/list/useMatchesGroup'
import type { FieldFlag, MatchRecord, TesseractStatus, DataLocation } from '@/api'

// Direct unit tests for the boot-time domain loaders useAppBoot fans into —
// matchesStore.load() (records + new-count), settingsStore.load() (dir /
// watch / exit-close / tesseract), and appStore.loadDataLocation(). The
// per-subsystem isolation contract is the point: one failed endpoint never
// blocks the others. EventsOn/Off + GetActiveParse are no-op'd so creating
// the store (which wires the SSE event-stream + parse-recovery) doesn't
// reach for the absent Wails runtime.
const api = vi.hoisted(() => ({
  GetMatchResults:       vi.fn(),
  GetScreenshotsDir:     vi.fn(),
  GetWatcherStatus:      vi.fn(),
  GetTesseractStatus:    vi.fn(),
  GetExitOnClose:        vi.fn(),
  GetNewScreenshotCount: vi.fn(),
  GetDataLocation:       vi.fn(),
  // The store now reads the coaching overlay, which brings the coach
  // store's own observers along; stub their reads so no unit test dials
  // an endpoint it isn't about.
  ListCoachReturns:        vi.fn(),
  GetCoachSessionMatches:  vi.fn(),
}))
vi.mock('@/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api')>()),
  ...api,
  EventsOn:       vi.fn(),
  EventsOff:      vi.fn(),
  GetActiveParse: vi.fn(async () => null),
  // The dossier's useOWData session-singleton lazy-fetches reference data at
  // store setup; resolve it so the test doesn't attempt a real localhost fetch.
  GetOWData:      vi.fn(async () => ({ heroes: [], maps: [], roles: {}, gameModes: [] })),
}))

function tess(over: Partial<TesseractStatus> = {}): TesseractStatus {
  return { state: 'ready', path: '/usr/bin/tesseract', found: true, version: '5.5.0', supported: true, error: '', default: '/usr/bin/tesseract', platform: 'darwin', bundled: false, ...over }
}
function rec(key: string): MatchRecord {
  return { match_key: key, source_files: [], data: { map: 'rialto', date: '2026-05-10' } }
}
const DATA_LOC = {
  base_dir: '/data', settings_path: '/data/settings.json',
  database_path: '/data/db/recall.db', screenshots_dir: '/srv/recall',
} as DataLocation

function setHappyDefaults() {
  api.GetMatchResults.mockResolvedValue([rec('m-1'), rec('m-2')])
  api.GetScreenshotsDir.mockResolvedValue('/srv/recall')
  api.GetWatcherStatus.mockResolvedValue({ enabled: true, watch_state: 'watching' })
  api.GetTesseractStatus.mockResolvedValue(tess())
  api.GetExitOnClose.mockResolvedValue(false)
  api.GetNewScreenshotCount.mockResolvedValue({ count: 3, parked: 0 })
  api.GetDataLocation.mockResolvedValue(DATA_LOC)
  api.ListCoachReturns.mockResolvedValue([])
  api.GetCoachSessionMatches.mockResolvedValue([rec('loan-1')])
}

const SESSION_VIEW = {
  player: { id: 'sable-id', handle: 'Sable', message: '' },
  exported_at: '2026-08-14T18:30:00Z',
  session_date: '2026-08-15',
  match_count: 1,
  coach_name: 'Ordo',
  summary: '',
  notes: [],
  handle_from_bundle: true,
  source: 'bundle' as const,
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  setHappyDefaults()
})

describe('matches store — load() boot coordinator', () => {
  it('the boot fan-out hydrates each store from its OWN loader', async () => {
    const matches = useMatchesStore()
    // The pending-count / failed-files observers live in the parse store now;
    // creating it is what puts those cluster siblings in the cache for load()
    // to refetch.
    const parse = useParseStore()
    const settings = useSettingsStore()
    const app = useAppStore()
    expect(matches.firstLoadPending).toBe(true)

    // dataLocation + the settings fields hydrate from their queries at
    // store setup — a macrotask tick lets the observers land the payloads.
    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    expect(matches.records.map(r => r.match_key)).toEqual(['m-1', 'm-2'])
    expect(settings.screenshotsDir).toBe('/srv/recall')
    expect(settings.watchEnabled).toBe(true)
    expect(settings.tesseractReady).toBe(true)
    expect(parse.newScreenshotCount).toBe(3)
    expect(app.dataLocation).toEqual(DATA_LOC)
    expect(matches.firstLoadPending).toBe(false)
  })

  it('isolates a GetMatchResults failure: records stay, the OTHER subsystems still load, Retry is wired', async () => {
    api.GetMatchResults.mockRejectedValue(new Error('database is locked'))
    const matches = useMatchesStore()
    const parse = useParseStore()
    const settings = useSettingsStore()
    const app = useAppStore()

    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    // The records ref is NOT blanked by the failure...
    expect(matches.records).toEqual([])
    // ...and the independent subsystems still applied (per-subsystem isolation).
    expect(settings.screenshotsDir).toBe('/srv/recall')
    expect(settings.tesseractReady).toBe(true)
    expect(parse.newScreenshotCount).toBe(3)
    // The error banner is armed with a Retry.
    expect(app.error).toContain('Could not load matches')
    expect(app.errorRetry).toBeTypeOf('function')
  })

  it('clears its own prior error once a later load() succeeds (errorRetry===load path)', async () => {
    api.GetMatchResults.mockRejectedValueOnce(new Error('database is locked'))
    const matches = useMatchesStore()
    const app = useAppStore()

    await matches.load()
    expect(app.error).toContain('Could not load matches')

    await matches.load() // GetMatchResults now resolves (happy default)
    expect(app.error).toBe('')
    expect(app.errorRetry).toBeNull()
  })

  it('does NOT clobber a working Tesseract probe — a probe failure flips found:false without blanking matches', async () => {
    api.GetTesseractStatus.mockRejectedValue(new Error('exec: "tesseract": not found'))
    const matches = useMatchesStore()
    const settings = useSettingsStore()

    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    // Probe failure → found:false (NOT a false "detected"), and matches still loaded.
    expect(settings.tesseractReady).toBe(false)
    expect(matches.records).toHaveLength(2)
  })

  // Overlay precedence is session > tour > real. The two overlays are
  // mutually exclusive by construction, so what these pin is both halves
  // of that exclusivity — not a race the ternary has to arbitrate.
  it('hands every view the LOANED corpus while a coaching session is open', async () => {
    seedQuery(qk.coach.session, SESSION_VIEW)
    seedQuery(qk.coach.matches, [rec('loan-1')])
    const matches = useMatchesStore()

    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    expect(matches.records.map(r => r.match_key)).toEqual(['loan-1'])
  })

  it('refuses to open the tour on top of a session — the coach keeps the player\'s data', async () => {
    seedQuery(qk.coach.session, SESSION_VIEW)
    seedQuery(qk.coach.matches, [rec('loan-1')])
    const matches = useMatchesStore()
    await new Promise(r => setTimeout(r, 0))

    await matches.onTourActiveChange(true)

    expect(matches.tourActive).toBe(false)
    expect(matches.records.map(r => r.match_key)).toEqual(['loan-1'])
  })

  // The demo chunk loads asynchronously. Escape landing before it arrived
  // closed the tour, and the chunk then switched the overlay back on — demo
  // records stuck over the real ones with no tour on screen to close.
  it('a tour closed while the demo data loads stays closed', async () => {
    const matches = useMatchesStore()
    const opening = matches.onTourActiveChange(true)
    await matches.onTourActiveChange(false)
    await opening

    expect(matches.tourActive).toBe(false)
    await new Promise(r => setTimeout(r, 0))
    expect(matches.records.map(r => r.match_key)).toEqual(['m-1', 'm-2'])
  })

  it('keeps demo records showing while the tour is active — the real fetch lands in the cache', async () => {
    const matches = useMatchesStore()
    await matches.onTourActiveChange(true) // overlays DEMO_MATCHES + flags tourActive
    const demoCount = matches.records.length
    expect(demoCount).toBeGreaterThan(0)

    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    // Demo data still on screen; the real fetch flowed into the cache and
    // shows the moment the tour closes — no stash/restore step.
    expect(matches.records).toHaveLength(demoCount)
    await matches.onTourActiveChange(false)
    expect(matches.records.map(r => r.match_key)).toEqual(['m-1', 'm-2'])
  })
})

// "Send matches out" on the Reviews tab and the palette's share action are
// one store action. What it must do, in order: land on Matches (the narrow
// is only visible there, and the dialog says "N matches"), then open the
// export dialog over the NARROWED keys — the set on screen, not the whole
// history — with the share intent set so the dialog opens in share mode.
// The masthead pulse is the only thing that says a watcher-driven parse
// brought records in while the user was looking at another tab — and it had
// no test at all. Pinned here so the store-to-store wiring that fires it has
// something to be checked against.
describe('matches store — the records pulse', () => {
  it('flashes when a reload brings in records the user has not seen', async () => {
    const matches = useMatchesStore()
    const parse = useParseStore()

    // Filling an empty cache is boot, not a delivery — no pulse.
    await matches.load()
    await new Promise(r => setTimeout(r, 0))
    expect(parse.recordsPulse).toBe(false)

    api.GetMatchResults.mockResolvedValue([rec('m-1'), rec('m-2'), rec('m-3')])
    await matches.load()
    expect(parse.recordsPulse).toBe(true)
  })

  // The normal path: a watcher parse streams each match into the cache as a
  // match-updated upsert BEFORE the run's closing reload. Counting the cache
  // before that reload saw the upserted rows as already there, so the pulse
  // never fired for exactly the deliveries it exists for.
  it('flashes for records that streamed in as upserts before the reload', async () => {
    const matches = useMatchesStore()
    const parse = useParseStore()
    await matches.load()
    await new Promise(r => setTimeout(r, 0))

    const delivered = [rec('m-1'), rec('m-2'), rec('m-3')]
    getQueryClient().setQueryData(qk.matches, delivered)
    api.GetMatchResults.mockResolvedValue(delivered)
    await matches.load()

    expect(parse.recordsPulse).toBe(true)
  })

  it('stays quiet when a reload returns the same records', async () => {
    const matches = useMatchesStore()
    const parse = useParseStore()

    await matches.load()
    await new Promise(r => setTimeout(r, 0))
    await matches.load()

    expect(parse.recordsPulse).toBe(false)
  })
})

describe('matches store — sending matches to a coach', () => {
  it('lands on Matches and opens the dialog over the narrowed set, meaning share', async () => {
    api.GetMatchResults.mockResolvedValue([
      rec('m-1'), { ...rec('m-2'), data: { map: 'ilios', date: '2026-05-11' } },
    ])
    const matches = useMatchesStore()
    const app = useAppStore()
    await matches.load()
    await new Promise(r => setTimeout(r, 0))
    await app.goToView('reviews')
    matches.matchesNarrow.pickedMaps.value = new Set(['rialto'])

    matches.requestShare(
      matches.matchesNarrow.narrowedRecords.value.map(r => r.match_key), 'narrow')

    // No navigation any more: the dialog names every match going out, so it
    // no longer has to drag the user to Matches to make "N matches" mean
    // something.
    expect(app.view).toBe('reviews')
    expect(matches.shareOpen).toBe(true)
    expect(matches.shareManifest.map(r => r.matchKey)).toEqual(['m-1'])
  })
})

// A reading the cross-check flagged stays out of every stat until the user
// confirms or edits it. The store applies that once, to `records`, so the
// dossier, the list rollups and every view downstream agree without each
// learning about flags.
function fought(key: string, elims: number, state?: FieldFlag['state']): MatchRecord {
  return {
    match_key: key,
    source_files: [`${key}.png`],
    data: {
      map: 'rialto', result: 'victory', date: '2026-05-10', finished_at: key === 'm-1' ? '22:00' : '22:20',
      eliminations: elims, assists: 10, deaths: 5,
      performance: {
        eliminations: { total: elims, avg_per_10min: elims },
        assists: { total: 10, avg_per_10min: 10 },
        deaths: { total: 5, avg_per_10min: 5 },
      },
    },
    ...(state ? { field_flags: [{
      field: 'data.eliminations', value: String(elims), checks: ['perf_total_vs_rate'], state,
      readings: [
        { source_file: `${key}.png`, origin: 'ocr', value: String(elims) },
        { source_file: `${key}.png`, origin: 'derived', value: '9' },
      ],
    }] } : {}),
  } as MatchRecord
}

async function loadWith(records: MatchRecord[]) {
  api.GetMatchResults.mockResolvedValue(records)
  const matches = useMatchesStore()
  await matches.load()
  await new Promise(r => setTimeout(r, 0))
  return matches
}

describe('matches store — flagged readings stay out of the stats', () => {
  it('averages KDA without a match whose eliminations are flagged', async () => {
    const matches = await loadWith([fought('m-1', 10), fought('m-2', 74, 'open')])
    const kda = matches.dossier.averageKDA.value

    expect(kda?.qualifyingMatches).toBe(1)
    expect(kda?.eliminations).toBe(10)
  })

  it.each(['confirmed', 'edited'] as const)('counts the match again once the flag is %s', async (state) => {
    const matches = await loadWith([fought('m-1', 10), fought('m-2', 74, state)])
    const kda = matches.dossier.averageKDA.value

    expect(kda?.qualifyingMatches).toBe(2)
    expect(kda?.eliminations).toBe(42)
  })

  it("leaves a flagged match out of its session's E/A/D average", async () => {
    const matches = await loadWith([fought('m-1', 10), fought('m-2', 74, 'open')])
    const { records } = storeToRefs(matches)
    const { groupedSections } = useMatchesGroup(records, ref('session'), ref('newest'))

    expect(groupedSections.value[0]?.rollup).toContain('avg 10/10/5')
  })

  it('shares every record nothing was left out of', async () => {
    const clean = fought('m-1', 10)
    const matches = await loadWith([clean, fought('m-2', 74, 'open')])

    // toRaw: the store hands records out through its reactive proxy.
    expect(toRaw(matches.records[0])).toBe(getQueryClient().getQueryData<MatchRecord[]>(qk.matches)?.[0])
    expect(matches.records[0]).toEqual(clean)
  })

  // The review needs the value it is asking about, so the flagged list is
  // taken from the records BEFORE anything was left out.
  it('lists the flagged records with their readings intact', async () => {
    const matches = await loadWith([fought('m-1', 10), fought('m-2', 74, 'open'), fought('m-3', 12, 'confirmed')])

    expect(matches.fieldFlagRecords.map(r => r.match_key)).toEqual(['m-2'])
    expect(matches.fieldFlagRecords[0]?.data.eliminations).toBe(74)
    expect(matches.openFieldFlagCount).toBe(1)
    expect(matches.leftOutFieldCount).toBe(1)
  })

  // A hidden match never reaches the stats, so nothing of it is "left out
  // of" them. Its flag is still review work.
  it('counts no field of a hidden match as left out of the stats', async () => {
    const matches = await loadWith([fought('m-1', 10), { ...fought('m-2', 74, 'open'), hidden: true }])

    expect(matches.leftOutFieldCount).toBe(0)
    expect(matches.openFieldFlagCount).toBe(1)
  })
})
