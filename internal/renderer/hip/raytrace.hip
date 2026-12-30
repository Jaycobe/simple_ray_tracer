// HIPRTC supplies the device math functions and thread indices.
struct V {
    float x, y, z;
    __device__ V operator+(V b) const { return {x+b.x, y+b.y, z+b.z}; }
    __device__ V operator-(V b) const { return {x-b.x, y-b.y, z-b.z}; }
    __device__ V operator*(float k) const { return {x*k, y*k, z*k}; }
    __device__ float dot(V b) const { return x*b.x + y*b.y + z*b.z; }
    __device__ V unit() const { return *this * (1.f / sqrtf(dot(*this))); }
};

struct Hit {
    V point, normal, color;
    float reflection;
};

constexpr float eps = 1e-5f;

__device__ bool closest(const float *scene, int count, V o, V d, float limit, Hit &h) {
    bool found = false;
    float a = d.dot(d);
    for (int i = 0; i < count; i++) {
        const float *s = scene + 4 + 8*i;
        V center{s[0], s[1], s[2]};
        V offset = o - center;
        float b = offset.dot(d);
        float disc = b*b - a*(offset.dot(offset) - s[3]*s[3]);
        if (disc < 0) continue;
        float root = sqrtf(disc);
        float t = (-b-root)/a;
        if (t <= eps) t = (-b+root)/a;
        if (t <= eps || t >= limit) continue;
        V p = o + d*t;
        h = {p, (p-center).unit(), {s[4],s[5],s[6]}, s[7]};
        limit = t;
        found = true;
    }
    if (d.y < 0) {
        float t = (scene[3]-o.y)/d.y;
        if (t > eps && t < limit) {
            V p = o + d*t;
            float check = fmodf(floorf(p.x)+floorf(p.z), 2.f) != 0 ? -0.12f : 0.12f;
            float shade = 0.3f + check*fminf(1.f, 100.f/(t*t));
            h = {p, {0,1,0}, V{0.8f,0.9f,1}*shade, 0.16f};
            return true;
        }
    }
    return found;
}

__device__ V trace(const float *scene, int count, V d, int depth) {
    V o{}, sum{};
    V light{scene[0],scene[1],scene[2]};
    float weight = 1;
    for (int bounce = 0; bounce <= depth; bounce++) {
        Hit h;
        if (!closest(scene, count, o, d, 1e30f, h)) {
            float y = fmaxf(0.f, d.y);
            V sky = V{0.82f,0.9f,1}*(1-y) + V{0.09f,0.25f,0.55f}*y;
            return sum + sky*weight;
        }
        V n = h.normal;
        o = h.point + n*eps;
        d = d - n*(2*d.dot(n));
        V delta = light-o;
        V l = delta.unit();
        float cosine = n.dot(l);
        V local = h.color*0.17f;
        Hit blocker;
        if (cosine > 0 && !closest(scene, count, o, l, sqrtf(delta.dot(delta)), blocker)) {
            float highlight = powf(fmaxf(0.f,d.dot(l)),80.f);
            local = local + h.color*(0.95f*cosine) + V{1,1,1}*highlight;
        }
        // Expand the CPU's recursive mix from the camera outward.
        float r = bounce == depth ? 0.f : h.reflection;
        sum = sum + local*(weight*(1-r));
        weight *= r;
    }
    return sum;
}

__device__ unsigned char channel(float sum) {
    return (unsigned char)(255.f*sqrtf(fminf(1.f,fmaxf(0.f,sum*0.25f))) + 0.5f);
}

extern "C" __global__ void render(unsigned char *out, int w, int h, int depth,
                                  const float *scene, int count) {
    int x = blockIdx.x*blockDim.x + threadIdx.x;
    int y = blockIdx.y*blockDim.y + threadIdx.y;
    if (x >= w || y >= h) return;
    V sum{};
    for (int dy = 0; dy < 2; dy++) {
        for (int dx = 0; dx < 2; dx++) {
            V d{(2*x+dx+0.5f-w)/h, (h-2*y-dy-0.5f)/h, -1};
            sum = sum + trace(scene, count, d.unit(), depth);
        }
    }
    unsigned char *pixel = out + 4*(y*w+x);
    pixel[0] = channel(sum.x);
    pixel[1] = channel(sum.y);
    pixel[2] = channel(sum.z);
    pixel[3] = 255;
}
