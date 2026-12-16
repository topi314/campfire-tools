// Makes recorded WebM files seekable.
//
// MediaRecorder writes WebM as a live stream: no duration and no seek index (Cues), so players show no
// length and can't jump forward. makeSeekable rewrites the container with both. The encoded video and audio
// are copied as they are.

const ID = {
    EBML: 0x1A45DFA3,
    SEGMENT: 0x18538067,
    INFO: 0x1549A966,
    TIMESTAMP_SCALE: 0x2AD7B1,
    DURATION: 0x4489,
    TRACKS: 0x1654AE6B,
    TRACK_ENTRY: 0xAE,
    TRACK_NUMBER: 0xD7,
    TRACK_TYPE: 0x83,
    CLUSTER: 0x1F43B675,
    TIMESTAMP: 0xE7,
    SIMPLE_BLOCK: 0xA3,
    BLOCK_GROUP: 0xA0,
    BLOCK: 0xA1,
    REFERENCE_BLOCK: 0xFB,
    CUES: 0x1C53BB6B,
    CUE_POINT: 0xBB,
    CUE_TIME: 0xB3,
    CUE_TRACK_POSITIONS: 0xB7,
    CUE_TRACK: 0xF7,
    CUE_CLUSTER_POSITION: 0xF1,
    SEEK_HEAD: 0x114D9B74,
    TAGS: 0x1254C367,
};

// Elements directly inside the segment. One of these ends a cluster that was written without a size.
const SEGMENT_CHILDREN = new Set([ID.INFO, ID.TRACKS, ID.CLUSTER, ID.CUES, ID.SEEK_HEAD, ID.TAGS]);

const DEFAULT_TIMESTAMP_SCALE = 1_000_000; // Nanoseconds per tick, so one tick is a millisecond.
const VIDEO_TRACK = 1;

// makeSeekable returns a copy of a recorded WebM blob with its duration and a seek index.
export async function makeSeekable(blob) {
    const bytes = new Uint8Array(await blob.arrayBuffer());
    const header = readElement(bytes, 0, bytes.length);
    if (header.id !== ID.EBML) {
        throw new Error("not a WebM file");
    }
    const segment = readElement(bytes, header.end, bytes.length);
    if (segment.id !== ID.SEGMENT) {
        throw new Error("WebM file has no segment");
    }

    let info = null;
    let tracks = null;
    const clusters = [];
    for (let pos = segment.start; pos < segment.end;) {
        const element = readElement(bytes, pos, segment.end);
        if (element.id === ID.CLUSTER) {
            const cluster = readCluster(bytes, element);
            clusters.push(cluster);
            pos = cluster.end;
            continue;
        }
        if (element.id === ID.INFO) {
            info = element;
        } else if (element.id === ID.TRACKS) {
            tracks = element;
        }
        pos = element.end;
    }
    if (!info || !tracks || clusters.length === 0) {
        throw new Error("WebM file is incomplete");
    }

    const videoTrack = findVideoTrack(bytes, tracks);
    const newInfo = encode(ID.INFO, infoWithDuration(bytes, info, clusters, videoTrack));
    const newTracks = bytes.subarray(tracks.offset, tracks.end);

    // Cue positions are written with a fixed width, so the size of the index is known before its values are.
    const cueSize = encodeCues(clusters, videoTrack, 0).length;
    const cues = encodeCues(clusters, videoTrack, newInfo.length + newTracks.length + cueSize);

    const body = [newInfo, newTracks, cues];
    for (const cluster of clusters) {
        body.push(elementHeader(ID.CLUSTER, cluster.end - cluster.start), bytes.subarray(cluster.start, cluster.end));
    }
    const size = body.reduce((sum, part) => sum + part.length, 0);
    return new Blob([bytes.subarray(header.offset, header.end), elementHeader(ID.SEGMENT, size), ...body], {type: blob.type});
}

// readElement reads the element header at pos. An element without a size runs until limit.
function readElement(bytes, pos, limit) {
    const idLength = Math.clz32(bytes[pos]) - 23;
    if (pos >= limit || idLength > 4) {
        throw new Error("invalid WebM element");
    }
    const id = readUint(bytes, pos, idLength);

    const sizePos = pos + idLength;
    const sizeLength = Math.clz32(bytes[sizePos]) - 23;
    if (sizePos >= limit || sizeLength > 8) {
        throw new Error("invalid WebM element size");
    }
    let size = bytes[sizePos] & (0xFF >> sizeLength);
    let unknown = size === (0xFF >> sizeLength);
    for (let i = 1; i < sizeLength; i++) {
        size = size * 256 + bytes[sizePos + i];
        unknown = unknown && bytes[sizePos + i] === 0xFF;
    }
    const start = sizePos + sizeLength;
    return {id, offset: pos, start, end: unknown ? limit : Math.min(start + size, limit), unknown};
}

function children(bytes, parent) {
    const list = [];
    for (let pos = parent.start; pos < parent.end;) {
        const element = readElement(bytes, pos, parent.end);
        list.push(element);
        pos = element.end;
    }
    return list;
}

// readCluster returns where a cluster's content starts and ends, and the time and keyframe flag of its blocks.
function readCluster(bytes, element) {
    const cluster = {start: element.start, end: element.end, blocks: []};
    let timestamp = 0;
    for (let pos = element.start; pos < element.end;) {
        const child = readElement(bytes, pos, element.end);
        if (element.unknown && SEGMENT_CHILDREN.has(child.id)) {
            cluster.end = pos;
            break;
        }
        if (child.id === ID.TIMESTAMP) {
            timestamp = readUint(bytes, child.start, child.end - child.start);
        } else if (child.id === ID.SIMPLE_BLOCK) {
            const block = readBlock(bytes, child, timestamp);
            cluster.blocks.push({...block, key: (block.flags & 0x80) !== 0});
        } else if (child.id === ID.BLOCK_GROUP) {
            const parts = children(bytes, child);
            const block = parts.find((p) => p.id === ID.BLOCK);
            if (block) {
                cluster.blocks.push({...readBlock(bytes, block, timestamp), key: !parts.some((p) => p.id === ID.REFERENCE_BLOCK)});
            }
        }
        pos = child.end;
    }
    return cluster;
}

function readBlock(bytes, element, clusterTimestamp) {
    const length = Math.clz32(bytes[element.start]) - 23;
    const track = readUint(bytes, element.start, length) - 2 ** (7 * length);
    const pos = element.start + length;
    const relative = ((bytes[pos] << 8 | bytes[pos + 1]) << 16) >> 16; // Signed 16 bit.
    return {track, time: clusterTimestamp + relative, flags: bytes[pos + 2]};
}

function findVideoTrack(bytes, tracks) {
    for (const entry of children(bytes, tracks).filter((e) => e.id === ID.TRACK_ENTRY)) {
        const fields = children(bytes, entry);
        const value = (id) => {
            const field = fields.find((f) => f.id === id);
            return field ? readUint(bytes, field.start, field.end - field.start) : 0;
        };
        if (value(ID.TRACK_TYPE) === VIDEO_TRACK) {
            return value(ID.TRACK_NUMBER);
        }
    }
    throw new Error("WebM file has no video track");
}

function infoWithDuration(bytes, info, clusters, videoTrack) {
    const fields = children(bytes, info).filter((f) => f.id !== ID.DURATION);
    const scaleField = fields.find((f) => f.id === ID.TIMESTAMP_SCALE);
    const scale = scaleField ? readUint(bytes, scaleField.start, scaleField.end - scaleField.start) : DEFAULT_TIMESTAMP_SCALE;

    let last = 0;
    let frames = 0;
    for (const cluster of clusters) {
        for (const block of cluster.blocks) {
            last = Math.max(last, block.time);
            frames += block.track === videoTrack ? 1 : 0;
        }
    }
    // The last frame is shown for about as long as the average one.
    const frame = frames > 1 ? last / (frames - 1) : 33_000_000 / scale;
    const duration = new Uint8Array(8);
    new DataView(duration.buffer).setFloat64(0, last + frame);
    return concat([...fields.map((f) => bytes.subarray(f.offset, f.end)), encode(ID.DURATION, duration)]);
}

// encodeCues writes one seek point per video keyframe. offset is where the first cluster starts in the segment.
function encodeCues(clusters, videoTrack, offset) {
    const points = [];
    let position = offset;
    for (const cluster of clusters) {
        for (const block of cluster.blocks) {
            if (block.track === videoTrack && block.key) {
                points.push(encode(ID.CUE_POINT, concat([
                    encode(ID.CUE_TIME, uint64(block.time)),
                    encode(ID.CUE_TRACK_POSITIONS, concat([
                        encode(ID.CUE_TRACK, uint64(videoTrack)),
                        encode(ID.CUE_CLUSTER_POSITION, uint64(position)),
                    ])),
                ])));
            }
        }
        const size = cluster.end - cluster.start;
        position += elementHeader(ID.CLUSTER, size).length + size;
    }
    return encode(ID.CUES, concat(points));
}

function readUint(bytes, pos, length) {
    let value = 0;
    for (let i = 0; i < length; i++) {
        value = value * 256 + bytes[pos + i];
    }
    return value;
}

function uint64(value) {
    const out = new Uint8Array(8);
    new DataView(out.buffer).setBigUint64(0, BigInt(value));
    return out;
}

function encode(id, content) {
    return concat([elementHeader(id, content.length), content]);
}

// elementHeader writes an element's id and its size as a fixed 8 byte number.
function elementHeader(id, size) {
    const idBytes = [];
    for (let rest = id; rest > 0; rest = Math.floor(rest / 256)) {
        idBytes.unshift(rest % 256);
    }
    const sizeBytes = uint64(size);
    sizeBytes[0] = 0x01;
    return concat([new Uint8Array(idBytes), sizeBytes]);
}

function concat(parts) {
    const out = new Uint8Array(parts.reduce((sum, part) => sum + part.length, 0));
    let pos = 0;
    for (const part of parts) {
        out.set(part, pos);
        pos += part.length;
    }
    return out;
}
